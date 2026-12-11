package search

import (
	"net/http"

	"hiotakuv2/internal/servercore"
)

// Register wires search routes.
func Register(mux *http.ServeMux, srv *servercore.Server) {
	mux.HandleFunc("GET /search", searchHandler(srv))
	mux.HandleFunc("GET /search-suggestions", searchSuggestionsHandler(srv))
	mux.HandleFunc("GET /subtitles/search", subtitleSearchHandler(srv))
}
