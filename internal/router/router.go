package router

import (
	"net/http"

	"hiotakuv2/internal/handlers/addon"
	"hiotakuv2/internal/handlers/catalog"
	"hiotakuv2/internal/handlers/detail"
	"hiotakuv2/internal/handlers/root"
	"hiotakuv2/internal/handlers/search"
	"hiotakuv2/internal/handlers/stream"
	"hiotakuv2/internal/servercore"
)

// New builds the full HTTP handler: all route groups behind CORS.
func New(srv *servercore.Server) http.Handler {
	mux := http.NewServeMux()
	root.Register(mux, srv)
	catalog.Register(mux, srv)
	search.Register(mux, srv)
	detail.Register(mux, srv)
	stream.Register(mux, srv)
	addon.Register(mux, srv)
	return corsMiddleware(srv.Config.AllowedOrigins, mux)
}
