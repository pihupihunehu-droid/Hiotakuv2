package catalog

import (
	"net/http"
	"strconv"

	"hiotakuv2/internal/httputil"
	"hiotakuv2/internal/mapper"
	"hiotakuv2/internal/servercore"
)

func tabHandler(srv *servercore.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tabID, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			httputil.WriteValidationError(w, "path", "tab_id", "Input should be a valid integer", "int_parsing")
			return
		}
		page, ok := httputil.QueryInt(w, r, "page", 1)
		if !ok {
			return
		}
		sess := srv.Session(w, r)
		res := sess.Client.GetCategories(tabID, page)
		data := servercore.DataOf(res)
		items := servercore.ListOf(data, "list", "items", "subjects")
		httputil.WriteJSON(w, http.StatusOK, map[string]any{
			"code": 0,
			"data": map[string]any{"list": mapper.FormatTabSections(items)},
		})
	}
}
