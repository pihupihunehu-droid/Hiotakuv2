package catalog

import (
	"net/http"

	"hiotakuv2/internal/servercore"
)

// GET /western — operating tab 19.
func westernHandler(srv *servercore.Server) http.HandlerFunc {
	return tabSectionsHandler(srv, 19)
}
