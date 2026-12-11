package catalog

import (
	"net/http"

	"hiotakuv2/internal/servercore"
)

// GET /nollywood — operating tab 28.
func nollywoodHandler(srv *servercore.Server) http.HandlerFunc {
	return tabSectionsHandler(srv, 28)
}
