package catalog

import (
	"net/http"

	"hiotakuv2/internal/httputil"
	"hiotakuv2/internal/mapper"
	"hiotakuv2/internal/servercore"
)

// tabSectionsHandler serves one operating-tab catalogue row as sections.
func tabSectionsHandler(srv *servercore.Server, categoryID int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, ok := httputil.QueryInt(w, r, "page", 1)
		if !ok {
			return
		}
		sess := srv.Session(w, r)
		res := sess.Client.GetCategories(categoryID, page)
		data := servercore.DataOf(res)
		items := servercore.ListOf(data, "list", "items", "subjects")
		httputil.WriteJSON(w, http.StatusOK, map[string]any{
			"code": 0,
			"data": map[string]any{"list": mapper.FormatTabSections(items)},
		})
	}
}
