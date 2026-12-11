package catalog

import (
	"net/http"

	"hiotakuv2/internal/httputil"
	"hiotakuv2/internal/mapper"
	"hiotakuv2/internal/servercore"
)

func discoveryHandler(srv *servercore.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess := srv.Session(w, r)
		res := sess.Client.GetDiscovery()
		data := servercore.DataOf(res)
		items := servercore.ListOf(data, "list", "items")
		mapped := servercore.MapList(items, mapper.MapItem)
		if len(mapped) > 20 {
			mapped = mapped[:20]
		}
		httputil.WriteJSON(w, http.StatusOK, map[string]any{"code": 0, "data": mapped})
	}
}
