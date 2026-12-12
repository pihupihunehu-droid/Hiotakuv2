package hentaitv

import (
	"net/http"

	"hiotakuv2/internal/httputil"
)

func catalogExtra() []any {
	return []any{
		map[string]any{"name": "search", "isRequired": false},
		map[string]any{"name": "skip", "isRequired": false},
	}
}

func manifestBody() map[string]any {
	return map[string]any{
		"id":          "in.hiotaku.hentaitv",
		"version":     "1.0.0",
		"name":        "HentaiTV",
		"description": "HentaiTV addon for Hiotaku — direct JSON API catalog, episodes, streams and subtitles.",
		"types":       []any{"series"},
		"idPrefixes":  []any{prefix},
		"resources":   []any{"catalog", "meta", "stream", "subtitles"},
		"catalogs": []any{
			map[string]any{"type": "series", "id": "recent", "name": "HentaiTV Recent", "extra": catalogExtra()},
		},
	}
}

func manifestHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		httputil.WriteJSON(w, http.StatusOK, manifestBody())
	}
}
