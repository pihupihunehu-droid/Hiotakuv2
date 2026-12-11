package catalog

import (
	"net/http"

	"hiotakuv2/internal/servercore"
)

// GET /asian — operating tab 18.
func asianHandler(srv *servercore.Server) http.HandlerFunc {
	return tabSectionsHandler(srv, 18)
}
