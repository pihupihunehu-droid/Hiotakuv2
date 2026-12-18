package stream

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"log"
	"net/http"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"hiotakuv2/internal/httputil"
	"hiotakuv2/internal/mapper"
	"hiotakuv2/internal/moviebox"
	"hiotakuv2/internal/servercore"
)

var probeHTTPClient = &http.Client{
	Timeout:   3 * time.Second,
	Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}},
}

var playHeaders = map[string]string{
	"User-Agent":  "MovieBox/4.0.02 (Android 14; Pixel 6)",
	"X-M-Version": "4.0.02",
}

func smap(v any) map[string]any {
	m, _ := v.(map[string]any)
	return m
}

func slist(m map[string]any, key string) []any {
	if list, ok := m[key].([]any); ok && list != nil {
		return list
	}
	return nil
}

func sstr(m map[string]any, key string) string {
	return mapper.Str(m[key])
}

func sint(v any) int {
	s := mapper.Str(v)
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return int(f)
	}
	return 0
}

func asStreamMaps(list []any) []map[string]any {
	out := []map[string]any{}
	for _, item := range list {
		if m, ok := item.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out
}

// GET /stream/{id} — resolves a playable stream URL + headers + subtitles.
func streamHandler(srv *servercore.Server) http.HandlerFunc {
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
		resourceID := r.URL.Query().Get("resource_id")
		sess := srv.Session(w, r)
		if season <= 0 || episode <= 0 {
			if s, e, found := FirstAvailableEpisode(sess.Client, subjectID); found {
				season, episode = s, e
			}
		}
		result := resolveStream(sess.Client, subjectID, season, episode, quality, resourceID)
		if result.ErrMsg != "" {
			httputil.WriteDetail(w, result.Status, result.ErrMsg)
			return
		}
		httputil.WriteJSON(w, http.StatusOK, result.Payload)
	}
}

type resolveResult struct {
	Payload map[string]any
	Status  int
	ErrMsg  string
}

// resolveStream reproduces the Python stream resolver phases:
// concurrent detail/play-info/resources, trap-clip recovery, H264-first
// probing, resource-mirror and cluster failover, duration probing and
// subtitle discovery.
func resolveStream(client *moviebox.Client, subjectID string, season, episode int, quality, resourceID string) resolveResult {
	// Phase 0: fetch detail, play-info/v2 and resource mirrors concurrently.
	var subjectDetail map[string]any
	var res map[string]any
	var res2 map[string]any
	var wg sync.WaitGroup
	wg.Add(3)
	go func() {
		defer wg.Done()
		subjectDetail = servercore.DataOf(client.GetMovieDetail(subjectID))
	}()
	go func() {
		defer wg.Done()
		res = client.PlayInfoV2(subjectID, &season, &episode)
	}()
	go func() {
		defer wg.Done()
		res2 = client.ResourcesV2(subjectID, season, episode, 1, 20)
	}()
	wg.Wait()
	if subjectDetail == nil {
		subjectDetail = map[string]any{}
	}
	if res == nil {
		res = map[string]any{}
	}
	if res2 == nil {
		res2 = map[string]any{}
	}

	isMovie := mapper.Str(firstNonNil(subjectDetail["subjectType"], subjectDetail["type"])) == "1"
	officialQuality := strings.ToLower(quality)
	if officialQuality == "" {
		officialQuality = "720p"
	}
	data := servercore.DataOf(res)
	streams := asStreamMaps(append(slist(data, "streams"), slist(data, "streamList")...))

	if isMovie && len(streams) == 0 {
		res = client.PlayInfoV2(subjectID, nil, nil)
		data = servercore.DataOf(res)
		streams = asStreamMaps(append(slist(data, "streams"), slist(data, "streamList")...))
	}
	if len(streams) == 0 {
		if isMovie {
			// Movies must omit se/ep for the legacy endpoint on some regions.
			params := map[string]any{"subjectId": subjectID}
			if resourceID != "" {
				params["resourceId"] = resourceID
			}
			res = client.Request("GET", "/wefeed-mobile-bff/subject-api/play-info", params, nil, moviebox.RequestOptions{Headers: playHeaders})
		} else {
			res = client.PlayInfo(subjectID, season, episode, resourceID)
		}
		data = servercore.DataOf(res)
		streams = asStreamMaps(append(slist(data, "streamList"), slist(data, "streams")...))
	}

	// Phase 2: resource mirror entries.
	r2Items := slist(servercore.DataOf(res2), "list")
	if isMovie && len(r2Items) == 0 {
		res2 = client.ResourcesV2(subjectID, 0, 0, 1, 20)
		r2Items = slist(servercore.DataOf(res2), "list")
	}
	for _, item := range r2Items {
		rItem := smap(item)
		if rItem == nil {
			continue
		}
		link := sstr(rItem, "resourceLink")
		if link == "" {
			link = sstr(rItem, "downloadUrl")
		}
		if link == "" {
			link = sstr(rItem, "url")
		}
		if link == "" {
			continue
		}
		qualityLabel := "Auto"
		if resStr := mapper.Str(rItem["resolution"]); resStr != "" {
			qualityLabel = resStr + "p"
		}
		streams = append(streams, map[string]any{
			"url":        link,
			"quality":    qualityLabel,
			"signCookie": sstr(rItem, "signCookie"),
			"codec":      sstr(rItem, "codecName"),
			"id":         mapper.Str(rItem["resourceId"]),
			"duration":   rItem["duration"],
		})
	}

	// Phase 3: trap-clip recovery via resource-position/v2.
	streams, placeholderCount := recoverTrapClips(client, subjectID, season, episode, isMovie, streams)

	// Phase 4: resourceDetectors from the detail payload.
	if len(streams) == 0 {
		streams = streamsFromDetectors(subjectDetail, season, episode, isMovie, resourceID)
	}

	streams = dedupeStreams(streams)

	globalCookie := cookieOr(sstr(res, "signCookie"), sstr(data, "signCookie"), client.CookieValue("signCookie"), client.Auth.Token())
	subtitlesSource := slist(data, "subTitleList")

	working, workingCookie := probePlayableStreams(streams, resourceID, officialQuality, globalCookie)

	// Phase 5: resource mirror rotation when nothing probed playable.
	if working == nil {
		working, workingCookie, subtitlesSource = mirrorRotation(client, subjectID, season, episode, isMovie, officialQuality, globalCookie, subtitlesSource)
	}

	// HEVC: prefer serving the raw H265 candidate for native players.
	for _, st := range streams {
		if isHEVCURL(sstr(st, "url")) {
			log.Printf("Detected HEVC/H.265. Serving raw stream for native player support")
			working = st
			workingCookie = cookieOr(sstr(st, "signCookie"), globalCookie)
			break
		}
	}

	// Phase 6: cluster rotation.
	if working == nil {
		working, workingCookie, subtitlesSource = clusterRotation(client, subjectID, season, episode, officialQuality, globalCookie, subtitlesSource)
	}

	if working == nil && len(streams) > 0 {
		working = streams[0]
		workingCookie = cookieOr(sstr(working, "signCookie"), globalCookie)
	}
	if working == nil {
		if placeholderCount > 0 {
			return resolveResult{Status: http.StatusServiceUnavailable, ErrMsg: "MovieBox is serving a placeholder clip instead of this title."}
		}
		return resolveResult{Status: http.StatusNotFound, ErrMsg: "No streams found."}
	}

	workingURL := sstr(working, "url")
	totalDuration := probeDuration(client, subjectID, subjectDetail, season, episode, workingURL, workingCookie)
	subtitles := discoverSubtitles(client, subjectID, episode, working, subtitlesSource)
	bestSub := ""
	for _, sub := range subtitles {
		smEntry := smap(sub)
		if smEntry == nil {
			continue
		}
		if sstr(smEntry, "lan") == "en" || strings.Contains(strings.ToLower(sstr(smEntry, "lanName")), "english") {
			bestSub = sstr(smEntry, "url")
			break
		}
	}
	if bestSub == "" && len(subtitles) > 0 {
		if first := smap(subtitles[0]); first != nil {
			bestSub = sstr(first, "url")
		}
	}

	lowerURL := strings.ToLower(workingURL)
	isDashOrHLS := strings.Contains(lowerURL, ".mpd") || strings.Contains(lowerURL, ".m3u8")
	referer := ""
	if isDashOrHLS {
		referer = "https://sportslive.wine"
	}
	headers := map[string]any{
		"User-Agent": "ExoPlayerLib/2.19.1",
		"Cookie":     workingCookie,
	}
	if referer != "" {
		headers["Referer"] = referer
	}
	qualitySet := map[string]bool{}
	qualityList := []any{}
	for _, st := range streams {
		if q := sstr(st, "quality"); q != "" && !qualitySet[q] {
			qualitySet[q] = true
			qualityList = append(qualityList, q)
		}
	}
	if subtitles == nil {
		subtitles = []any{}
	}

	return resolveResult{Payload: map[string]any{
		"url":          workingURL,
		"cookie":       workingCookie,
		"duration":     totalDuration,
		"subtitles":    subtitles,
		"subtitle_url": nilOrString(bestSub),
		"isHls":        strings.Contains(lowerURL, ".m3u8"),
		"streamId":     working["id"],
		"qualityList":  qualityList,
		"episode":      episode,
		"season":       season,
		"referer":      referer,
		"headers":      headers,
	}}
}

func firstNonNil(values ...any) any {
	for _, v := range values {
		if v != nil {
			return v
		}
	}
	return nil
}

func nilOrString(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func cookieOr(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

func recoverTrapClips(client *moviebox.Client, subjectID string, season, episode int, isMovie bool, streams []map[string]any) ([]map[string]any, int) {
	recovered := []map[string]any{}
	placeholders := 0
	for _, st := range streams {
		url := sstr(st, "url")
		rid := mapper.Str(st["id"])
		if !isFakeStreamURL(url) {
			recovered = append(recovered, st)
			continue
		}
		placeholders++
		if rid == "" {
			continue
		}
		recRes := client.RecoverResourcePositionV2(subjectID, rid, url)
		for _, recItem := range slist(servercore.DataOf(recRes), "list") {
			rm := smap(recItem)
			if rm == nil {
				continue
			}
			if mapper.Str(rm["resourceId"]) != "" && mapper.Str(rm["resourceId"]) != rid {
				continue
			}
			if !isMovie {
				rSe := mapper.Str(firstNonNil(rm["se"], rm["season"]))
				rEp := mapper.Str(firstNonNil(rm["ep"], rm["episode"]))
				if rSe != "" && rEp != "" && (sint(rSe) != season || sint(rEp) != episode) {
					continue
				}
			}
			realLink := sstr(rm, "resourceLink")
			if realLink == "" {
				realLink = sstr(rm, "url")
			}
			if realLink == "" || isFakeStreamURL(realLink) {
				continue
			}
			if !strings.HasPrefix(realLink, "http://") && !strings.HasPrefix(realLink, "https://") {
				continue
			}
			qualityLabel := sstr(st, "quality")
			if qualityLabel == "" {
				qualityLabel = "Auto"
			}
			if resStr := mapper.Str(rm["resolution"]); resStr != "" {
				qualityLabel = resStr + "p"
			}
			dur := rm["duration"]
			if dur == nil {
				dur = st["duration"]
			}
			recovered = append(recovered, map[string]any{
				"url":        realLink,
				"quality":    qualityLabel,
				"signCookie": cookieOr(sstr(rm, "signCookie"), sstr(st, "signCookie")),
				"codec":      cookieOr(sstr(rm, "codecName"), sstr(st, "codec")),
				"id":         cookieOr(mapper.Str(rm["resourceId"]), rid),
				"duration":   dur,
			})
			break
		}
	}
	return recovered, placeholders
}

func streamsFromDetectors(detail map[string]any, season, episode int, isMovie bool, resourceID string) []map[string]any {
	out := []map[string]any{}
	for _, det := range slist(detail, "resourceDetectors") {
		dm := smap(det)
		if dm == nil {
			continue
		}
		if resourceID != "" && mapper.Str(dm["resourceId"]) != resourceID {
			continue
		}
		for _, resItem := range slist(dm, "resolutionList") {
			rm := smap(resItem)
			if rm == nil {
				continue
			}
			if !isMovie {
				itemSe := mapper.Str(firstNonNil(rm["se"], rm["season"]))
				itemEp := mapper.Str(firstNonNil(rm["ep"], rm["episode"]))
				if itemSe != "" && itemEp != "" && (sint(itemSe) != season || sint(itemEp) != episode) {
					continue
				}
			}
			streamURL := sstr(rm, "resourceLink")
			if streamURL == "" {
				streamURL = sstr(rm, "downloadUrl")
			}
			if streamURL == "" || isFakeStreamURL(streamURL) {
				continue
			}
			qualityLabel := "Auto"
			if resStr := mapper.Str(rm["resolution"]); resStr != "" {
				qualityLabel = resStr + "p"
			}
			dur := firstNonNil(rm["duration"], dm["duration"])
			if dur == nil {
				dur = 0
			}
			out = append(out, map[string]any{
				"url":        streamURL,
				"quality":    qualityLabel,
				"signCookie": cookieOr(sstr(dm, "signCookie"), sstr(rm, "signCookie")),
				"codec":      cookieOr(sstr(rm, "codecName"), sstr(dm, "codecName")),
				"id":         cookieOr(mapper.Str(rm["resourceId"]), mapper.Str(dm["resourceId"])),
				"duration":   dur,
			})
		}
	}
	return out
}

func dedupeStreams(streams []map[string]any) []map[string]any {
	seen := map[string]bool{}
	out := []map[string]any{}
	for _, st := range streams {
		base := sstr(st, "url")
		if idx := strings.Index(base, "?"); idx >= 0 {
			base = base[:idx]
		}
		if base != "" {
			if seen[base] {
				continue
			}
			seen[base] = true
		}
		out = append(out, st)
	}
	return out
}

func probePlayableStreams(streams []map[string]any, resourceID, officialQuality, globalCookie string) (map[string]any, string) {
	sortedStreams := append([]map[string]any(nil), streams...)
	sort.SliceStable(sortedStreams, func(i, j int) bool {
		ri := streamRank(sortedStreams[i], resourceID, officialQuality)
		rj := streamRank(sortedStreams[j], resourceID, officialQuality)
		if ri[0] != rj[0] {
			return ri[0] < rj[0]
		}
		if ri[1] != rj[1] {
			return ri[1] < rj[1]
		}
		return ri[2] < rj[2]
	})
	// Pass 1: playable non-HEVC stream.
	for _, st := range sortedStreams {
		url := sstr(st, "url")
		if url == "" {
			continue
		}
		lower := strings.ToLower(url)
		if strings.Contains(lower, "h265") || strings.Contains(lower, "x265") || strings.Contains(lower, "hev1") {
			continue
		}
		cookie := cookieOr(sstr(st, "signCookie"), globalCookie)
		if probeStreamURL(url, cookie) {
			return st, cookie
		}
	}
	// Pass 2: playable HEVC fallback.
	for _, st := range sortedStreams {
		url := sstr(st, "url")
		if url == "" {
			continue
		}
		cookie := cookieOr(sstr(st, "signCookie"), globalCookie)
		if probeStreamURL(url, cookie) {
			return st, cookie
		}
	}
	return nil, ""
}

func streamRank(st map[string]any, resourceID, officialQuality string) [3]int {
	url := strings.ToLower(sstr(st, "url"))
	stID := mapper.Str(st["id"])
	ridRank := 1
	if resourceID != "" && stID == resourceID {
		ridRank = 0
	}
	qualRank := 1
	if officialQuality != "" && strings.Contains(strings.ToLower(sstr(st, "quality")), officialQuality) {
		qualRank = 0
	}
	codecRank := 5
	switch {
	case strings.Contains(url, "h265") || strings.Contains(url, "x265") || strings.Contains(url, "hev1"):
		codecRank = 10
	case strings.Contains(url, ".mp4"):
		codecRank = 0
	case strings.Contains(url, ".m3u8"):
		codecRank = 1
	}
	return [3]int{ridRank, codecRank, qualRank}
}

func probeStreamURL(targetURL, cookie string) bool {
	headers := map[string]string{"User-Agent": "ExoPlayerLib/2.19.1"}
	if cookie != "" {
		headers["Cookie"] = cookie
	}
	lower := strings.ToLower(targetURL)
	if strings.Contains(lower, ".mpd") || strings.Contains(lower, ".m3u8") {
		headers["Referer"] = "https://sportslive.wine"
	}
	req, err := http.NewRequest("HEAD", targetURL, nil)
	if err != nil {
		return false
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := probeHTTPClient.Do(req)
	if err != nil {
		return false
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	if resp.StatusCode == 200 || resp.StatusCode == 206 || resp.StatusCode == 302 {
		return true
	}
	if resp.StatusCode == 405 {
		req2, err := http.NewRequest("GET", targetURL, nil)
		if err != nil {
			return false
		}
		for k, v := range headers {
			req2.Header.Set(k, v)
		}
		req2.Header.Set("Range", "bytes=0-0")
		resp2, err := probeHTTPClient.Do(req2)
		if err != nil {
			return false
		}
		_, _ = io.Copy(io.Discard, resp2.Body)
		resp2.Body.Close()
		return resp2.StatusCode == 200 || resp2.StatusCode == 206
	}
	return false
}

func mirrorRotation(client *moviebox.Client, subjectID string, season, episode int, isMovie bool, officialQuality, globalCookie string, subtitlesSource []any) (map[string]any, string, []any) {
	var rIDs []string
	detRes := client.Request("GET", "/wefeed-mobile-bff/subject-api/get", map[string]any{"subjectId": subjectID}, nil, moviebox.RequestOptions{Headers: playHeaders})
	for _, det := range slist(servercore.DataOf(detRes), "resourceDetectors") {
		if dm := smap(det); dm != nil && mapper.Str(dm["resourceId"]) != "" {
			rIDs = append(rIDs, mapper.Str(dm["resourceId"]))
		}
	}
	if len(rIDs) == 0 {
		listRes := client.Request("GET", "/wefeed-mobile-bff/subject-api/see-list-v2", map[string]any{
			"subjectId": subjectID, "page": 1, "pageSize": 20, "seeType": 1,
		}, nil, moviebox.RequestOptions{Headers: playHeaders})
		for _, item := range slist(servercore.DataOf(listRes), "items") {
			if im := smap(item); im != nil && mapper.Str(im["id"]) != "" {
				rIDs = append(rIDs, mapper.Str(im["id"]))
			}
		}
	}

	for _, rid := range rIDs {
		baseParams := map[string]any{"subjectId": subjectID, "resourceId": rid}
		if !isMovie {
			baseParams["se"] = season
			baseParams["ep"] = episode
			baseParams["season"] = season
			baseParams["episode"] = episode
		}
		withQuality := map[string]any{}
		for k, v := range baseParams {
			withQuality[k] = v
		}
		withQuality["quality"] = officialQuality

		pInfo := client.Request("GET", "/wefeed-mobile-bff/subject-api/play-info", withQuality, nil, moviebox.RequestOptions{Headers: playHeaders})
		pData := servercore.DataOf(pInfo)
		pStreams := asStreamMaps(append(slist(pData, "streamList"), slist(pData, "streams")...))
		if len(pStreams) == 0 {
			pInfo = client.Request("GET", "/wefeed-mobile-bff/subject-api/play-info", baseParams, nil, moviebox.RequestOptions{Headers: playHeaders})
			pData = servercore.DataOf(pInfo)
			pStreams = asStreamMaps(append(slist(pData, "streamList"), slist(pData, "streams")...))
		}
		filtered := []map[string]any{}
		for _, ps := range pStreams {
			if sstr(ps, "url") != "" && !isFakeStreamURL(sstr(ps, "url")) {
				filtered = append(filtered, ps)
			}
		}
		if len(filtered) == 0 {
			continue
		}
		working := filtered[0]
		if strings.Contains(sstr(working, "url"), "hakunaymatata") {
			if req, err := http.NewRequest("HEAD", sstr(working, "url"), nil); err == nil {
				req.Header.Set("User-Agent", "ExoPlayerLib/2.19.1")
				if resp, err := probeHTTPClient.Do(req); err == nil {
					resp.Body.Close()
				}
			}
		}
		cookie := cookieOr(sstr(pInfo, "signCookie"), sstr(pData, "signCookie"), sstr(working, "signCookie"), client.CookieValue("signCookie"), globalCookie)
		if subs := slist(pData, "subTitleList"); len(subs) > 0 {
			subtitlesSource = subs
		}
		return working, cookie, subtitlesSource
	}
	return nil, "", subtitlesSource
}

func clusterRotation(client *moviebox.Client, subjectID string, season, episode int, officialQuality, globalCookie string, subtitlesSource []any) (map[string]any, string, []any) {
	clusters := []struct{ base, endpoint string }{
		{"https://apig.inmoviebox.com", "/wefeed-mobile-bff/subject-api/play-info"},
		{"https://api5.aoneroom.com", "/wefeed-mobile-bff/subject-api/play-info"},
		{"https://api-sin.aoneroom.com", "/wefeed-mobile-bff/subject-api/play-info"},
		{"https://v-ios.aoneroom.com", "/wefeed-mobile-bff/subject-api/play-info"},
		{"https://h5-api.aoneroom.com", "/wefeed-h5api-bff/subject/detail-rec"},
		{"https://h5.aoneroom.com", "/index/video/v_detail"},
	}
	for _, cluster := range clusters {
		params := map[string]any{"subjectId": subjectID, "se": season, "ep": episode, "quality": officialQuality}
		if strings.Contains(cluster.endpoint, "detail-rec") {
			params["perPage"] = 12
			params["page"] = 1
		}
		opts := moviebox.RequestOptions{Headers: playHeaders, BaseOverride: cluster.base}
		var fbRes map[string]any
		if strings.Contains(cluster.endpoint, "v_detail") {
			fbRes = client.Request("POST", cluster.endpoint, nil, params, opts)
		} else {
			fbRes = client.Request("GET", cluster.endpoint, params, nil, opts)
		}
		fbData := servercore.DataOf(fbRes)
		srcs := asStreamMaps(append(slist(fbData, "streamList"), slist(fbData, "streams")...))
		if len(srcs) == 0 && sstr(fbData, "url") != "" {
			srcs = []map[string]any{fbData}
		}
		for _, cand := range srcs {
			url := sstr(cand, "url")
			if url == "" || isFakeStreamURL(url) {
				continue
			}
			cookie := cookieOr(sstr(cand, "signCookie"), sstr(fbRes, "signCookie"), sstr(fbData, "signCookie"), client.CookieValue("signCookie"), globalCookie)
			if probeStreamURL(url, cookie) {
				if subs := slist(fbData, "subTitleList"); len(subs) > 0 {
					subtitlesSource = subs
				}
				return cand, cookie, subtitlesSource
			}
		}
	}
	return nil, "", subtitlesSource
}

func probeDuration(client *moviebox.Client, subjectID string, detail map[string]any, season, episode int, workingURL, workingCookie string) int {
	runtimeStr := mapper.Str(firstNonNil(detail["runtime"], detail["duration"], detail["totalDuration"]))
	for _, sl := range slist(detail, "seasonList") {
		slm := smap(sl)
		if slm == nil || mapper.Str(slm["season"]) != strconv.Itoa(season) {
			continue
		}
		for _, epItem := range slist(slm, "episodeList") {
			em := smap(epItem)
			if em == nil || mapper.Str(em["episode"]) != strconv.Itoa(episode) {
				continue
			}
			if v := mapper.Str(firstNonNil(em["runtime"], em["duration"], em["totalDuration"])); v != "" && v != "0" {
				runtimeStr = v
			}
			break
		}
		break
	}
	total := parseDurationSeconds(runtimeStr)
	sourceMethod := "metadata"

	suspicious := total < 600 || total > 15000
	if suspicious && strings.HasSuffix(strings.ToLower(workingURL), ".m3u8") {
		if dur := parseHLSDuration(workingURL, workingCookie); dur > 0 {
			total = dur
			sourceMethod = "hls-parse"
		}
	}
	if sourceMethod == "metadata" && suspicious {
		if dur := ffprobeDuration(workingURL, workingCookie); dur > 0 {
			total = dur
			sourceMethod = "ffprobe"
		}
	}
	if total < 60 {
		total = 3600
	}
	log.Printf("DURATION LOCK [%s]: %s S%dE%d -> %ds (source: %s)", sourceMethod, subjectID, season, episode, total, runtimeStr)
	return total
}

func parseDurationSeconds(runtimeStr string) int {
	if runtimeStr == "" {
		return 0
	}
	if strings.Contains(runtimeStr, ":") {
		parts := strings.Split(runtimeStr, ":")
		nums := make([]int, 0, len(parts))
		for _, p := range parts {
			n, err := strconv.Atoi(strings.TrimSpace(p))
			if err != nil {
				return 0
			}
			nums = append(nums, n)
		}
		if len(nums) == 3 {
			return nums[0]*3600 + nums[1]*60 + nums[2]
		}
		if len(nums) == 2 {
			return nums[0]*60 + nums[1]
		}
		return 0
	}
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, runtimeStr)
	if digits == "" {
		return 0
	}
	n, err := strconv.Atoi(digits)
	if err != nil {
		return 0
	}
	return n * 60
}

func parseHLSDuration(url, cookie string) int {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return 0
	}
	req.Header.Set("User-Agent", "ExoPlayerLib/2.18.7")
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
	httpClient := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	resp, err := httpClient.Do(req)
	if err != nil || resp.StatusCode != 200 {
		return 0
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0
	}
	total := 0.0
	for _, line := range strings.Split(string(body), "\n") {
		if strings.HasPrefix(line, "#EXTINF:") {
			rest := strings.TrimPrefix(line, "#EXTINF:")
			if comma := strings.Index(rest, ","); comma >= 0 {
				rest = rest[:comma]
			}
			if f, err := strconv.ParseFloat(strings.TrimSpace(rest), 64); err == nil {
				total += f
			}
		}
	}
	return int(total)
}

func ffprobeDuration(url, cookie string) int {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	headersArg := fmt.Sprintf("Cookie: %s\r\nUser-Agent: ExoPlayerLib/2.18.7\r\n", cookie)
	cmd := exec.CommandContext(ctx, "ffprobe", "-v", "error", "-show_entries", "format=duration",
		"-of", "default=noprint_wrappers=1:nokey=1", "-headers", headersArg, url)
	out, err := cmd.Output()
	if err != nil {
		return 0
	}
	text := strings.TrimSpace(string(out))
	if idx := strings.Index(text, "\n"); idx >= 0 {
		text = text[:idx]
	}
	f, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if err != nil || f <= 0 {
		return 0
	}
	return int(f)
}

var captionHeaders = map[string]string{
	"User-Agent":  "Dalvik/2.1.0 (Linux; U; Android 13; SM-S918B Build/TP1A.220624.014)",
	"X-M-Version": "11.7.0",
}

func discoverSubtitles(client *moviebox.Client, subjectID string, episode int, working map[string]any, subtitlesSource []any) []any {
	all := []any{}
	seen := map[string]bool{}
	addTrack := func(sub map[string]any) {
		if sub == nil {
			return
		}
		url := sstr(sub, "url")
		if url == "" || strings.Contains(url, "aa348f2541d13ffe") {
			return
		}
		if size := sint(sub["size"]); size > 0 && size <= 50 {
			return
		}
		if seen[url] {
			return
		}
		seen[url] = true
		lanName := sstr(sub, "lanName")
		if lanName == "" {
			lanName = sstr(sub, "lan")
		}
		if lanName == "" {
			lanName = "Unknown"
		}
		sub["lanName"] = lanName
		all = append(all, sub)
	}
	for _, sub := range subtitlesSource {
		addTrack(smap(sub))
	}

	resourceID := mapper.Str(working["id"])
	if resourceID == "" || resourceID == "None" {
		detRes := client.Request("GET", "/wefeed-mobile-bff/subject-api/get", map[string]any{"subjectId": subjectID}, nil, moviebox.RequestOptions{Headers: captionHeaders})
		if detectors := slist(servercore.DataOf(detRes), "resourceDetectors"); len(detectors) > 0 {
			if dm := smap(detectors[0]); dm != nil {
				resourceID = cookieOr(mapper.Str(dm["resourceId"]), subjectID)
			}
		}
		if resourceID == "" {
			resourceID = subjectID
		}
	}
	extRes := client.Request("GET", "/wefeed-mobile-bff/subject-api/get-ext-captions", map[string]any{
		"resourceId": resourceID, "subjectId": subjectID, "episode": episode,
	}, nil, moviebox.RequestOptions{Headers: captionHeaders})
	extData := servercore.DataOf(extRes)
	for _, sub := range append(slist(extData, "extCaptions"), slist(extData, "list")...) {
		addTrack(smap(sub))
	}
	return all
}
