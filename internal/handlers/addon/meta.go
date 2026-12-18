package addon

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"hiotakuv2/internal/httputil"
	"hiotakuv2/internal/mapper"
	"hiotakuv2/internal/moviebox"
	"hiotakuv2/internal/servercore"
)

// metaHandler serves /meta/{type}/{id}.json — title detail (+ episodes
// for series).
func metaHandler(srv *servercore.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		reqType := r.PathValue("type")
		subjectID, ok := parseTitleID(r.PathValue("id"))
		if !ok {
			httputil.WriteDetail(w, http.StatusNotFound, "not found")
			return
		}
		sess := srv.Session(w, r)
		client := sess.Client

		res := client.GetMovieDetail(subjectID)
		data := servercore.DataOf(res)
		if len(data) == 0 || (mapper.Str(data["title"]) == "" && mapper.Str(data["name"]) == "") {
			httputil.WriteDetail(w, http.StatusNotFound, "not found")
			return
		}
		mi := mapper.MapItem(data)
		metaType := typeForSubjectType(firstNonNil(mi["subjectType"], data["subjectType"], data["type"]))
		if reqType == "movie" || reqType == "series" {
			// Trust the requested type only when it agrees with detail;
			// a series request for a movie still returns the movie meta.
			if metaType != reqType && !hasEpisodesHint(data) {
				metaType = reqType
			}
		}

		poster := mapper.Str(mi["poster"])
		meta := map[string]any{
			"id":          titleID(subjectID),
			"type":        metaType,
			"name":        mapper.Str(mi["title"]),
			"poster":      poster,
			"background":  poster,
			"description": mapper.Str(mi["description"]),
			"genres":      extractGenres(data),
			"cast":        extractCast(data),
		}
		if year := mapper.Str(mi["releaseTime"]); year != "" && year != "N/A" {
			meta["releaseInfo"] = year
		}
		if runtime := mapper.Str(mi["runtime"]); runtime != "" {
			meta["runtime"] = runtime
		}

		if metaType == "series" {
			epRes := client.GetEpisodeList(subjectID)
			videos := buildVideos(subjectID, epRes, poster)
			meta["videos"] = videos
		}

		httputil.WriteJSON(w, http.StatusOK, map[string]any{"meta": meta})
	}
}

func firstNonNil(values ...any) any {
	for _, v := range values {
		if v != nil && mapper.Str(v) != "" {
			return v
		}
	}
	return nil
}

func hasEpisodesHint(data map[string]any) bool {
	return len(servercore.ListOf(data, "seasonList")) > 0
}

func extractGenres(data map[string]any) []any {
	genres := []any{}
	for _, key := range []string{"genres", "genreList", "categories"} {
		list, ok := data[key].([]any)
		if !ok {
			continue
		}
		for _, item := range list {
			switch t := item.(type) {
			case string:
				if t != "" {
					genres = append(genres, t)
				}
			case map[string]any:
				name := mapper.Str(t["name"])
				if name == "" {
					name = mapper.Str(t["title"])
				}
				if name != "" {
					genres = append(genres, name)
				}
			}
		}
		if len(genres) > 0 {
			break
		}
	}
	return genres
}

func extractCast(data map[string]any) []any {
	cast := []any{}
	for _, member := range servercore.ListOf(data, "staffList", "actorList") {
		m, ok := member.(map[string]any)
		if !ok {
			continue
		}
		name := mapper.Str(m["name"])
		if name == "" {
			name = mapper.Str(m["actorName"])
		}
		if name != "" {
			cast = append(cast, name)
		}
	}
	return cast
}

// buildVideos flattens season-info into episode entries with addon ids.
func buildVideos(subjectID string, res map[string]any, poster string) []any {
	data := servercore.DataOf(res)
	rawSeasons := servercore.ListOf(data, "seasons")
	if len(rawSeasons) == 0 {
		rawSeasons = servercore.ListOf(res, "seasons")
	}
	if len(rawSeasons) == 0 {
		rawSeasons = servercore.ListOf(data, "seasonList", "list")
	}

	videos := []any{}
	seasonKeys := []string{"allEp", "epList", "episodeList", "episodes", "list", "items"}
	for _, rawSeason := range rawSeasons {
		sm, ok := rawSeason.(map[string]any)
		if !ok {
			continue
		}
		num := mapper.Str(firstNonNil(sm["se"], sm["seasonNumber"]))
		if num == "" {
			num = "1"
		}
		seasonNum, err := strconv.Atoi(num)
		if err != nil {
			seasonNum = 1
		}

		type epEntry struct {
			num   int
			title string
		}
		var eps []epEntry
		for _, key := range seasonKeys {
			pool, exists := sm[key]
			if !exists || pool == nil {
				continue
			}
			if poolStr, isStr := pool.(string); isStr {
				for _, eNum := range strings.Split(poolStr, ",") {
					if n, err := strconv.Atoi(strings.TrimSpace(eNum)); err == nil {
						eps = append(eps, epEntry{n, fmt.Sprintf("Episode %d", n)})
					}
				}
			} else if list, isList := pool.([]any); isList {
				for _, item := range list {
					if im, isMap := item.(map[string]any); isMap {
						en := mapper.Str(firstNonNil(im["ep"], im["episodeNumber"], im["episode_number"]))
						if n, err := strconv.Atoi(en); err == nil {
							title := mapper.Str(im["title"])
							if title == "" {
								title = fmt.Sprintf("Episode %d", n)
							}
							eps = append(eps, epEntry{n, title})
						}
					} else if n, err := strconv.Atoi(mapper.Str(item)); err == nil {
						eps = append(eps, epEntry{n, fmt.Sprintf("Episode %d", n)})
					}
				}
			}
			if len(eps) > 0 {
				break
			}
		}
		if len(eps) == 0 {
			if n, err := strconv.Atoi(mapper.Str(firstNonNil(sm["maxEp"], sm["max_ep"]))); err == nil && n > 0 {
				for i := 1; i <= n; i++ {
					eps = append(eps, epEntry{i, fmt.Sprintf("Episode %d", i)})
				}
			}
		}

		for _, ep := range eps {
			video := map[string]any{
				"id":       episodeID(subjectID, seasonNum, ep.num),
				"season":   seasonNum,
				"episode":  ep.num,
				"title":    ep.title,
				"overview": "",
			}
			if poster != "" {
				video["thumbnail"] = poster
			}
			videos = append(videos, video)
		}
	}
	return videos
}

// firstAvailableEpisode returns the first season/episode advertised by the
// upstream episode list. Some series start at season 13 (e.g. Bigg Boss),
// so assuming (1,1) for a bare title id would return "No streams found".
func firstAvailableEpisode(client *moviebox.Client, subjectID string) (int, int, bool) {
	epRes := client.GetEpisodeList(subjectID)
	for _, video := range buildVideos(subjectID, epRes, "") {
		vm, ok := video.(map[string]any)
		if !ok {
			continue
		}
		season, err1 := strconv.Atoi(mapper.Str(vm["season"]))
		episode, err2 := strconv.Atoi(mapper.Str(vm["episode"]))
		if err1 == nil && err2 == nil && season > 0 && episode > 0 {
			return season, episode, true
		}
	}
	return 0, 0, false
}
