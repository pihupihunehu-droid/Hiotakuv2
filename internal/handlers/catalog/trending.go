package catalog

import (
	"net/http"

	"hiotakuv2/internal/httputil"
	"hiotakuv2/internal/mapper"
	"hiotakuv2/internal/servercore"
)

func trendingHandler(srv *servercore.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess := srv.Session(w, r)
		candidates := []map[string]any{
			sess.Client.GetTrending(),
			sess.Client.GetHomeList(1, 1),
			sess.Client.GetCategories(1, 1),
		}
		for _, res := range candidates {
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
			if len(mapped) > 0 {
				httputil.WriteJSON(w, http.StatusOK, map[string]any{"code": 0, "data": mapped})
				return
			}
		}
		httputil.WriteJSON(w, http.StatusOK, map[string]any{
			"code": 0, "data": []any{},
			"meta": map[string]any{"source": "moviebox", "empty": true},
		})
	}
}
