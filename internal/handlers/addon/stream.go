package addon

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"hiotakuv2/internal/handlers/stream"
	"hiotakuv2/internal/httputil"
	"hiotakuv2/internal/servercore"
)

var qualityPattern = regexp.MustCompile(`(?i)(\d{3,4}p)`)

// streamHandler serves /stream/{type}/{id}.json. For series the id is an
// episode id (mbox-<subjectId>:<season>:<episode>, colons may arrive
// URL-encoded as %3A — Go's mux decodes path values once). For movies the
// id is the title id.
//
// Streams are returned through the media proxy (playable without custom
// headers), plus a direct entry carrying the upstream headers for players
// that support them.
func streamHandler(srv *servercore.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		reqType := r.PathValue("type")
		rawID := r.PathValue("id")

		var subjectID string
		season, episode := 1, 1
		bareSeries := false
		if reqType == "series" {
			sid, s, e, ok := parseEpisodeID(rawID)
			if !ok {
				// Tolerate a bare title id for series too.
				if tid, ok2 := parseTitleID(rawID); ok2 {
					sid = tid
					bareSeries = true
				} else {
					httputil.WriteDetail(w, http.StatusNotFound, "unknown episode id")
					return
				}
			} else {
				subjectID = sid
				season, episode = s, e
			}
			if subjectID == "" {
				subjectID = sid
			}
		} else {
			sid, ok := parseTitleID(rawID)
			if !ok {
				httputil.WriteDetail(w, http.StatusNotFound, "unknown title id")
				return
			}
			subjectID = sid
		}

		sess := srv.Session(w, r)
		resolved, ok := stream.ResolveStream(sess.Client, subjectID, season, episode, "", "")
		if !ok && bareSeries {
			// Season numbering does not always start at 1. Fall back to the
			// first episode advertised by the title when given a bare id.
			if s, e, found := stream.FirstAvailableEpisode(sess.Client, subjectID); found {
				season, episode = s, e
				resolved, ok = stream.ResolveStream(sess.Client, subjectID, season, episode, "", "")
			}
		}
		if !ok {
			httputil.WriteDetail(w, http.StatusNotFound, "No streams found.")
			return
		}

		prefix := proxyPrefixFor(r)
		ext := streamExtension(resolved.URL)
		filename := fmt.Sprintf("moviebox-%s-s%d-e%d%s", subjectID, season, episode, ext)
		manifestName := "file" + ext
		if ext == ".mpd" || ext == ".m3u8" {
			manifestName = "index" + ext
		}

		token := newProxyToken(&proxyEntry{URL: resolved.URL, Cookie: resolved.Cookie, Referer: resolved.Referer})
		proxyURL := absoluteURL(r, prefix+"/proxy/"+token+"/"+manifestName)

		description := describeStream(resolved.URL)
		streams := []any{
			map[string]any{
				"name":        "HiotakuV2",
				"description": description,
				"url":         proxyURL,
				"behaviorHints": map[string]any{
					"filename": filename,
				},
			},
			map[string]any{
				"name":        "HiotakuV2 Direct",
				"description": description + " · direct",
				"url":         resolved.URL,
				"headers": map[string]any{
					"User-Agent": "ExoPlayerLib/2.19.1",
					"Cookie":     resolved.Cookie,
					"Referer":    resolved.Referer,
				},
				"behaviorHints": map[string]any{
					"filename": filename,
				},
			},
		}
		httputil.WriteJSON(w, http.StatusOK, map[string]any{"streams": streams})
	}
}

func streamExtension(rawURL string) string {
	lower := strings.ToLower(rawURL)
	switch {
	case strings.Contains(lower, ".mpd"):
		return ".mpd"
	case strings.Contains(lower, ".m3u8"):
		return ".m3u8"
	case strings.Contains(lower, ".mp4"):
		return ".mp4"
	default:
		return ".mp4"
	}
}

func describeStream(rawURL string) string {
	quality := "Auto"
	if m := qualityPattern.FindString(rawURL); m != "" {
		quality = m
	}
	format := strings.TrimPrefix(streamExtension(rawURL), ".")
	return strings.ToUpper(quality) + " · " + strings.ToUpper(format)
}
