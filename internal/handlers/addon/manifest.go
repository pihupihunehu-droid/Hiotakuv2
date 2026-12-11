package addon

import (
	"net/http"

	"hiotakuv2/internal/httputil"
	"hiotakuv2/internal/servercore"
)

func catalogExtra() []any {
	return []any{
		map[string]any{"name": "search", "isRequired": false},
		map[string]any{"name": "skip", "isRequired": false},
	}
}

func manifestBody() map[string]any {
	return map[string]any{
		"id":          "in.hiotakuv2.moviebox",
		"version":     "1.0.0",
		"name":        "HiotakuV2",
		"description": "HiotakuV2 catalogue: movies, series and anime with Hindi dubs and subtitles.",
		"types":       []any{"movie", "series"},
		"idPrefixes":  []any{idPrefix},
		"resources":   []any{"catalog", "meta", "stream", "subtitles"},
		"catalogs": []any{
			map[string]any{"type": "movie", "id": "featured", "name": "HiotakuV2 Movies", "extra": catalogExtra()},
			map[string]any{"type": "movie", "id": "trending", "name": "HiotakuV2 Trending Movies", "extra": catalogExtra()},
			map[string]any{"type": "series", "id": "featured", "name": "HiotakuV2 Series", "extra": catalogExtra()},
			map[string]any{"type": "series", "id": "anime", "name": "HiotakuV2 Anime", "extra": catalogExtra()},
			map[string]any{"type": "series", "id": "trending", "name": "HiotakuV2 Trending Series", "extra": catalogExtra()},
		},
	}
}

func manifestHandler(srv *servercore.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		httputil.WriteJSON(w, http.StatusOK, manifestBody())
	}
}
