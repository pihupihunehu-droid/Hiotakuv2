package stream

import (
	"crypto/tls"
	"fmt"
	"io"
	"log"
	"net/http"
	"os/exec"
	"strings"

	"hiotakuv2/internal/httputil"
	"hiotakuv2/internal/moviebox"
	"hiotakuv2/internal/servercore"
)

// GET /download/{id} — streams a downloadable file (MP4 passthrough with
// Range support, or ffmpeg-remuxed MPEG-TS for DASH/HLS sources).
func downloadHandler(srv *servercore.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		subjectID := r.PathValue("id")
		season, ok := httputil.QueryInt(w, r, "season", 1)
		if !ok {
			return
		}
		episode, ok := httputil.QueryInt(w, r, "episode", 1)
		if !ok {
			return
		}
		quality := r.URL.Query().Get("quality")
		if quality == "" {
			quality = "720p"
		}
		title := r.URL.Query().Get("title")
		if title == "" {
			title = "Movie"
		}
		sess := srv.Session(w, r)
		client := sess.Client
		if season <= 0 || episode <= 0 {
			if s, e, found := FirstAvailableEpisode(client, subjectID); found {
				season, episode = s, e
			}
		}

		var data map[string]any
		var streams []map[string]any

		// Priority 1: carrier 301 raw MP4 mirrors.
		cRes := client.Request("POST", "/index/video/v_detail", nil, map[string]any{
			"subjectId": subjectID, "carrier": "301", "quality": quality,
		}, moviebox.RequestOptions{})
		data = servercore.DataOf(cRes)
		streams = asStreamMaps(append(slist(data, "streamList"), slist(data, "streams")...))

		// Priority 2: mobile play-info (DASH/HLS).
		if len(streams) == 0 {
			pRes := client.PlayInfo(subjectID, season, episode, "")
			data = servercore.DataOf(pRes)
			streams = asStreamMaps(append(slist(data, "streamList"), slist(data, "streams")...))
		}
		if len(streams) == 0 {
			// Last resort: reuse the playback resolver, which also tries
			// resource mirrors and legacy play-info variants.
			resolved := resolveStream(client, subjectID, season, episode, quality, "")
			if resolved.ErrMsg == "" && resolved.Payload != nil {
				if u := sstr(resolved.Payload, "url"); u != "" {
					streams = []map[string]any{{
						"url":        u,
						"signCookie": sstr(resolved.Payload, "cookie"),
					}}
				}
			}
		}
		if len(streams) == 0 {
			httputil.WriteDetail(w, http.StatusNotFound, "No downloadable mirrors found")
			return
		}

		filtered := []map[string]any{}
		for _, st := range streams {
			if sstr(st, "url") != "" && !isFakeStreamURL(sstr(st, "url")) {
				filtered = append(filtered, st)
			}
		}
		streams = filtered
		if len(streams) == 0 {
			httputil.WriteDetail(w, http.StatusServiceUnavailable, "MovieBox is serving a placeholder clip instead of this title.")
			return
		}

		var match map[string]any
		for _, st := range streams {
			if strings.Contains(strings.ToLower(sstr(st, "url")), ".mp4") {
				match = st
				break
			}
		}
		if match == nil {
			match = streams[0]
		}
		url := sstr(match, "url")
		cookie := cookieOr(sstr(data, "signCookie"), sstr(match, "signCookie"))
		if url == "" {
			httputil.WriteDetail(w, http.StatusNotFound, "No downloadable mirrors found")
			return
		}

		cleanTitle := cleanDownloadTitle(title)
		lowerURL := strings.ToLower(url)

		// Case 1: native MP4 — proxy with byte-range support.
		if strings.Contains(lowerURL, ".mp4") {
			proxyMP4(w, r, url, cookie, cleanTitle, season, episode)
			return
		}

		// Case 2: DASH/HLS — remux to MPEG-TS via ffmpeg (seekable, no moov).
		filename := fmt.Sprintf("%s_S%d_E%d.ts", cleanTitle, season, episode)
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
		w.Header().Set("Content-Type", "video/mp2t")
		headersArg := fmt.Sprintf("Cookie: %s\r\nUser-Agent: ExoPlayerLib/2.18.7\r\n", cookie)
		cmd := exec.Command("ffmpeg", "-y", "-hide_banner", "-loglevel", "error",
			"-headers", headersArg, "-i", url, "-c", "copy", "-f", "mpegts", "-")
		cmd.Stderr = nil
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			log.Printf("ffmpeg pipe failed: %v", err)
			return
		}
		if err := cmd.Start(); err != nil {
			log.Printf("ffmpeg start failed: %v", err)
			return
		}
		_, _ = io.Copy(w, stdout)
		_ = cmd.Wait()
	}
}

func cleanDownloadTitle(title string) string {
	var sb strings.Builder
	for _, ch := range title {
		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == ' ' || ch == '-' || ch == '_' {
			sb.WriteRune(ch)
		}
	}
	return strings.TrimSpace(sb.String())
}

func proxyMP4(w http.ResponseWriter, r *http.Request, url, cookie, cleanTitle string, season, episode int) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		httputil.WriteDetail(w, http.StatusBadGateway, "Failed to build upstream request")
		return
	}
	req.Header.Set("User-Agent", "ExoPlayerLib/2.18.7")
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
	if rangeHeader := r.Header.Get("Range"); rangeHeader != "" {
		req.Header.Set("Range", rangeHeader)
	}
	upstreamClient := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	resp, err := upstreamClient.Do(req)
	if err != nil {
		httputil.WriteDetail(w, http.StatusBadGateway, "Upstream media unavailable")
		return
	}
	defer resp.Body.Close()

	filename := fmt.Sprintf("%s_S%d_E%d.mp4", cleanTitle, season, episode)
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	if v := resp.Header.Get("Accept-Ranges"); v != "" {
		w.Header().Set("Accept-Ranges", v)
	} else {
		w.Header().Set("Accept-Ranges", "bytes")
	}
	if v := resp.Header.Get("Content-Length"); v != "" {
		w.Header().Set("Content-Length", v)
	}
	if v := resp.Header.Get("Content-Range"); v != "" {
		w.Header().Set("Content-Range", v)
	}
	w.Header().Set("Content-Type", "video/mp4")
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, resp.Body)
}
