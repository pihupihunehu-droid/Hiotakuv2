package catalog

import (
	"net/http"

	"hiotakuv2/internal/servercore"
)

// Register wires all catalogue routes, one handler file per endpoint.
func Register(mux *http.ServeMux, srv *servercore.Server) {
	mux.HandleFunc("GET /home", homeHandler(srv))
	mux.HandleFunc("GET /trending", trendingHandler(srv))
	mux.HandleFunc("GET /movies", moviesHandler(srv))
	mux.HandleFunc("GET /anime", animeHandler(srv))
	mux.HandleFunc("GET /rankings", rankingsHandler(srv))
	mux.HandleFunc("GET /discovery", discoveryHandler(srv))
	mux.HandleFunc("GET /short-tv", shortTVHandler(srv))
	mux.HandleFunc("GET /asian", asianHandler(srv))
	mux.HandleFunc("GET /western", westernHandler(srv))
	mux.HandleFunc("GET /nollywood", nollywoodHandler(srv))
	mux.HandleFunc("GET /tab/{id}", tabHandler(srv))
}
