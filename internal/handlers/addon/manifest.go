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
		"name":        "MovieBox",
		"description": "MovieBox catalogue: movies, series and anime with Hindi dubs and subtitles, via Hiotakuv2.",
		"types":       []any{"movie", "series"},
		"idPrefixes":  []any{idPrefix},
		"resources":   []any{"catalog", "meta", "stream", "subtitles"},
		"catalogs": []any{
			map[string]any{"type": "movie", "id": "featured", "name": "MovieBox Movies", "extra": catalogExtra()},
			map[string]any{"type": "movie", "id": "trending", "name": "MovieBox Trending Movies", "extra": catalogExtra()},
			map[string]any{"type": "series", "id": "featured", "name": "MovieBox Series", "extra": catalogExtra()},
			map[string]any{"type": "series", "id": "anime", "name": "MovieBox Anime", "extra": catalogExtra()},
			map[string]any{"type": "series", "id": "trending", "name": "MovieBox Trending Series", "extra": catalogExtra()},
		},
	}
}

func manifestHandler(srv *servercore.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		httputil.WriteJSON(w, http.StatusOK, manifestBody())
	}
}
