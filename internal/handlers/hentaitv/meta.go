package hentaitv

import (
	"net/http"
	"strconv"
	"strings"

	htv "hiotakuv2/internal/hentaitv"
	"hiotakuv2/internal/httputil"
)

func metaHandler(client *htv.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("type") != "series" {
			httputil.WriteDetail(w, http.StatusNotFound, "not found")
			return
		}
		id := r.PathValue("id")
		titleSlug, ok := parseSeriesID(id)
		if !ok {
			if epSlug, ok2 := parseEpisodeID(id); ok2 {
				v, found := client.FindBySlug(epSlug)
				if found {
					titleSlug = v.TitleSlug
					ok = true
				}
			}
		}
		if !ok || titleSlug == "" {
			httputil.WriteDetail(w, http.StatusNotFound, "not found")
			return
		}

		episodes, err := client.EpisodesForTitle(titleSlug)
		if err != nil || len(episodes) == 0 {
			httputil.WriteDetail(w, http.StatusNotFound, "not found")
			return
		}

		first := episodes[0]
		name := first.Title
		if name == "" {
			name = strings.ReplaceAll(titleSlug, "-", " ")
		}
		poster := htv.ImageURL(first.Cover)
		if poster == "" {
			poster = htv.ImageURL(first.Thumb)
		}
		description := first.Description
		if description == "" {
			description = name
		}

		videos := []any{}
		for _, ep := range episodes {
			thumb := htv.ImageURL(ep.Thumb)
			if thumb == "" {
				thumb = htv.ImageURL(ep.Cover)
			}
			if thumb == "" {
				thumb = poster
			}
			epNum := ep.Ep
			if epNum < 1 {
				epNum = 1
			}
			v := map[string]any{
				"id":      episodeID(ep.Slug),
				"title":   "Episode " + strconv.Itoa(epNum),
				"season":  1,
				"episode": epNum,
			}
			if thumb != "" {
				v["thumbnail"] = thumb
			}
			if ep.Description != "" {
				v["overview"] = ep.Description
			}
			videos = append(videos, v)
		}

		meta := map[string]any{
			"id":          seriesID(titleSlug),
			"type":        "series",
			"name":        name,
			"description": description,
			"videos":      videos,
		}
		if poster != "" {
			meta["poster"] = poster
			meta["background"] = poster
		}
		httputil.WriteJSON(w, http.StatusOK, map[string]any{"meta": meta})
	}
}
