package search

import (
	"net/http"
	"strings"

	"hiotakuv2/internal/httputil"
	"hiotakuv2/internal/moviebox"
	"hiotakuv2/internal/servercore"
)

var subtitleSearchHeaders = map[string]string{
	"User-Agent":  "Dalvik/2.1.0 (Linux; U; Android 13; SM-S918B Build/TP1A.220624.014)",
	"X-M-Version": "11.7.0",
}

// GET /subtitles/search?query=... — external subtitle search.
func subtitleSearchHandler(srv *servercore.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query().Get("query")
		if strings.TrimSpace(query) == "" {
			httputil.WriteJSON(w, http.StatusOK, map[string]any{"code": 0, "data": map[string]any{"list": []any{}}})
			return
		}
		sess := srv.Session(w, r)
		res := sess.Client.Request("GET", "/wefeed-mobile-bff/subject-api/subtitle-search", map[string]any{
			"q": query,
		}, nil, moviebox.RequestOptions{Headers: subtitleSearchHeaders})
		data := servercore.DataOf(res)
		list := servercore.ListOf(data, "items", "list")
		httputil.WriteJSON(w, http.StatusOK, map[string]any{"code": 0, "data": map[string]any{"list": list}})
	}
}
