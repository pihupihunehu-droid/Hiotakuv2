package router

import (
	"net/http"

	"hiotakuv2/internal/handlers/addon"
	"hiotakuv2/internal/handlers/catalog"
	"hiotakuv2/internal/handlers/detail"
	hentaitvaddon "hiotakuv2/internal/handlers/hentaitv"
	"hiotakuv2/internal/handlers/root"
	"hiotakuv2/internal/handlers/search"
	"hiotakuv2/internal/handlers/stream"
	"hiotakuv2/internal/hentaitv"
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
	hentaitvaddon.Register(mux, hentaitv.New())
	return corsMiddleware(srv.Config.AllowedOrigins, mux)
}
