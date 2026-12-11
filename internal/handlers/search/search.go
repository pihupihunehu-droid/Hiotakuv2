package search

import (
	"net/http"
	"strings"

	"hiotakuv2/internal/httputil"
	"hiotakuv2/internal/mapper"
	"hiotakuv2/internal/servercore"
)

// GET /search?q=... — keyword search across the catalogue.
func searchHandler(srv *servercore.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q, present := httputil.RequiredQuery(w, r, "q")
		if !present {
			return
		}
		page, ok := httputil.QueryInt(w, r, "page", 1)
		if !ok {
			return
		}
		subjectType, ok := httputil.QueryInt(w, r, "subject_type", 0)
		if !ok {
			return
		}
		typePtr, ok := httputil.QueryIntPtr(w, r, "type")
		if !ok {
			return
		}
		sess := srv.Session(w, r)
		srv.SetSessionCookie(w, sess.ID)

		if strings.TrimSpace(q) == "" {
			httputil.WriteJSON(w, http.StatusOK, map[string]any{"code": 0, "data": map[string]any{"items": []any{}}})
			return
		}
		effectiveType := subjectType
		if typePtr != nil {
			effectiveType = *typePtr
		}
		res := sess.Client.Search(strings.TrimSpace(q), page, 20, effectiveType)
		items := mapper.ExtractItems(res, 0)
		mapped := []any{}
		for _, item := range items {
			if m, ok := item.(map[string]any); ok {
				mapped = append(mapped, mapper.MapItem(m))
			}
		}
		if len(mapped) > 40 {
			mapped = mapped[:40]
		}
		httputil.WriteJSON(w, http.StatusOK, map[string]any{"code": 0, "data": map[string]any{"items": mapped}})
	}
}
