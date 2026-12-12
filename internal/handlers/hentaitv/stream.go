package hentaitv

import (
	"net/http"
	"strings"

	htv "hiotakuv2/internal/hentaitv"
	"hiotakuv2/internal/httputil"
)

func streamHandler(client *htv.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		slug, ok := parseEpisodeID(id)
		if !ok {
			httputil.WriteDetail(w, http.StatusNotFound, "unknown id")
			return
		}

		video, found := client.FindBySlug(slug)
		if !found || strings.TrimSpace(video.EmbedURL) == "" {
			httputil.WriteDetail(w, http.StatusNotFound, "No streams found.")
			return
		}

		info, err := client.ResolveStream(video.EmbedURL)
		if err != nil || strings.TrimSpace(info.MP4) == "" {
			httputil.WriteJSON(w, http.StatusOK, map[string]any{
				"streams": []any{
					map[string]any{
						"name":        "HentaiTV",
						"description": "Embed",
						"externalUrl": video.EmbedURL,
					},
				},
			})
			return
		}

		streams := []any{
			map[string]any{
				"name":        "HentaiTV",
				"description": "Direct MP4",
				"url":         info.MP4,
				"behaviorHints": map[string]any{
					"notWebReady": false,
					"filename":    slug + ".mp4",
				},
			},
			map[string]any{
				"name":        "HentaiTV Embed",
				"description": "Web player",
				"externalUrl": video.EmbedURL,
			},
		}
		httputil.WriteJSON(w, http.StatusOK, map[string]any{"streams": streams})
	}
}
