package search

import (
	"net/http"

	"hiotakuv2/internal/httputil"
	"hiotakuv2/internal/mapper"
	"hiotakuv2/internal/servercore"
)

// GET /search-suggestions?q=... — autocomplete suggestions or trending terms.
func searchSuggestionsHandler(srv *servercore.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess := srv.Session(w, r)
		srv.SetSessionCookie(w, sess.ID)
		q := r.URL.Query().Get("q")

		var items []any
		if q != "" {
			res := sess.Client.Search(q, 1, 20, 0)
			// Search responses nest items under varying envelopes (and the
			// payload itself may be a list), so flatten like /search does.
			items = mapper.ExtractItems(res, 0)
		} else {
			res := sess.Client.GetSearchSuggestions()
			data, hasData := res["data"].(map[string]any)
			if !hasData {
				httputil.WriteJSON(w, http.StatusOK, map[string]any{"code": 0, "data": []any{}})
				return
			}
			items = servercore.ListOf(data, "list", "items", "movie", "subjects")
		}

		suggestions := []any{}
		for _, item := range items {
			switch t := item.(type) {
			case string:
				if t != "" {
					suggestions = append(suggestions, t)
				}
			case map[string]any:
				s := mapper.Str(t["keyword"])
				if s == "" {
					s = mapper.Str(t["title"])
				}
				if s == "" {
					s = mapper.Str(t["name"])
				}
				if s != "" {
					suggestions = append(suggestions, s)
				}
			}
		}
		httputil.WriteJSON(w, http.StatusOK, map[string]any{"code": 0, "data": suggestions})
	}
}
