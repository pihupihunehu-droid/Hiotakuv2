package catalog

import (
	"net/http"

	"hiotakuv2/internal/httputil"
	"hiotakuv2/internal/mapper"
	"hiotakuv2/internal/servercore"
)

func rankingsHandler(srv *servercore.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tabID, ok := httputil.QueryInt(w, r, "tabId", 1)
		if !ok {
			return
		}
		sess := srv.Session(w, r)
		srv.SetSessionCookie(w, sess.ID)
		variants := []string{"/wefeed-mobile-bff/tab/ranking-list", "/tab/ranking-list", "/subject-api/ranking-list"}
		for _, variant := range variants {
			res := sess.Client.GetRankings(variant, tabID)
			data, hasData := res["data"].(map[string]any)
			if !hasData || data == nil {
				continue
			}
			formatted := []any{}
			if subjects, ok := data["subjects"].([]any); ok && len(subjects) > 0 {
				items := servercore.MapList(subjects, mapper.MapItem)
				if len(items) > 10 {
					items = items[:10]
				}
				formatted = append(formatted, map[string]any{"title": "Top Rankings", "items": items})
			} else {
				lists := servercore.ListOf(data, "lists", "list")
				for _, entry := range lists {
					lm, ok := entry.(map[string]any)
					if !ok {
						continue
					}
					title := mapper.Str(lm["name"])
					if title == "" {
						title = mapper.Str(lm["title"])
					}
					if title == "" {
						title = "Rankings"
					}
					items := servercore.ListOf(lm, "items", "list")
					if len(items) > 0 {
						mapped := servercore.MapList(items, mapper.MapItem)
						if len(mapped) > 10 {
							mapped = mapped[:10]
						}
						formatted = append(formatted, map[string]any{"title": title, "items": mapped})
					}
				}
			}
			if len(formatted) > 0 {
				httputil.WriteJSON(w, http.StatusOK, map[string]any{"code": 0, "data": formatted})
				return
			}
		}
		httputil.WriteJSON(w, http.StatusOK, map[string]any{"code": 0, "data": []any{}})
	}
}
