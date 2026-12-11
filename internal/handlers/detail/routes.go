package detail

import (
	"net/http"

	"hiotakuv2/internal/servercore"
)

// Register wires detail routes.
func Register(mux *http.ServeMux, srv *servercore.Server) {
	mux.HandleFunc("GET /detail/{id}", detailHandler(srv))
	mux.HandleFunc("GET /episodes/{id}", episodesHandler(srv))
}
