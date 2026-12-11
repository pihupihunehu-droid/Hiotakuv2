package catalog

import (
	"net/http"

	"hiotakuv2/internal/servercore"
)

// GET /movies — operating tab 2.
func moviesHandler(srv *servercore.Server) http.HandlerFunc {
	return tabSectionsHandler(srv, 2)
}
