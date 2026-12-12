package hentaitv

import (
	"net/http"
	"strings"

	htv "hiotakuv2/internal/hentaitv"
	"hiotakuv2/internal/httputil"
)

func subtitlesHandler(client *htv.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		slug, ok := parseEpisodeID(id)
		if !ok {
			httputil.WriteJSON(w, http.StatusOK, map[string]any{"subtitles": []any{}})
			return
		}
		video, found := client.FindBySlug(slug)
		if !found || strings.TrimSpace(video.EmbedURL) == "" {
			httputil.WriteJSON(w, http.StatusOK, map[string]any{"subtitles": []any{}})
			return
		}
		info, err := client.ResolveStream(video.EmbedURL)
		if err != nil || strings.TrimSpace(info.Subtitle) == "" {
			httputil.WriteJSON(w, http.StatusOK, map[string]any{"subtitles": []any{}})
			return
		}
		subs := []any{
			map[string]any{
				"id":    "htv-sub-" + slug + "-en",
				"lang":  "eng",
				"label": "English",
				"url":   info.Subtitle,
			},
		}
		httputil.WriteJSON(w, http.StatusOK, map[string]any{"subtitles": subs})
	}
}
