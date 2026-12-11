package catalog

import (
	"net/http"

	"hiotakuv2/internal/servercore"
)

// GET /short-tv — operating tab 13.
func shortTVHandler(srv *servercore.Server) http.HandlerFunc {
	return tabSectionsHandler(srv, 13)
}
