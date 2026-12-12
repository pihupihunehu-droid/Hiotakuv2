package hentaitv

import (
	"net/http"
	"net/url"
	"strconv"

	htv "hiotakuv2/internal/hentaitv"
	"hiotakuv2/internal/httputil"
)

func catalogHandler(client *htv.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		catalogType := r.PathValue("type")
		catalogID := r.PathValue("id")
		if catalogType != "series" || catalogID != "recent" {
			httputil.WriteJSON(w, http.StatusOK, map[string]any{"metas": []any{}})
			return
		}
		search := ""
		skip := 0
		if extras := r.PathValue("extras"); extras != "" {
			values, err := url.ParseQuery(extras)
			if err == nil {
				search = values.Get("search")
				if n, err := strconv.Atoi(values.Get("skip")); err == nil && n > 0 {
					skip = n
				}
			}
		}

		var videos []htv.Video
		var err error
		if search != "" {
			videos, err = client.Search(search)
		} else {
			page := skip/28 + 1
			videos, err = client.Browse(page)
		}
		if err != nil {
			httputil.WriteJSON(w, http.StatusOK, map[string]any{"metas": []any{}})
			return
		}

		seen := map[string]bool{}
		metas := []any{}
		for _, v := range videos {
			if v.TitleSlug == "" || v.Title == "" {
				continue
			}
			if seen[v.TitleSlug] {
				continue
			}
			seen[v.TitleSlug] = true
			poster := htv.ImageURL(v.Cover)
			if poster == "" {
				poster = htv.ImageURL(v.Thumb)
			}
			if poster == "" {
				continue
			}
			metas = append(metas, map[string]any{
				"id":          seriesID(v.TitleSlug),
				"type":        "series",
				"name":        v.Title,
				"poster":      poster,
				"background":  poster,
				"description": v.Title,
			})
		}

		if skip > 0 && search == "" {
			within := skip % 28
			if within >= len(metas) {
				metas = []any{}
			} else if within > 0 {
				metas = metas[within:]
			}
		}
		httputil.WriteJSON(w, http.StatusOK, map[string]any{"metas": metas})
	}
}
