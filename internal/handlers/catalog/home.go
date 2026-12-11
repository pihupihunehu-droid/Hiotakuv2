package catalog

import (
	"net/http"

	"hiotakuv2/internal/servercore"
)

// GET /home — operating tab 1 (trending feed).
func homeHandler(srv *servercore.Server) http.HandlerFunc {
	return tabSectionsHandler(srv, 1)
}
