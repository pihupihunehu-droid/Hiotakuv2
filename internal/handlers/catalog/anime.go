package catalog

import (
	"net/http"

	"hiotakuv2/internal/servercore"
)

// GET /anime — operating tab 8.
func animeHandler(srv *servercore.Server) http.HandlerFunc {
	return tabSectionsHandler(srv, 8)
}
