package stream

import (
	"net/http"

	"hiotakuv2/internal/servercore"
)

// Register wires playback routes.
func Register(mux *http.ServeMux, srv *servercore.Server) {
	mux.HandleFunc("GET /stream/{id}", streamHandler(srv))
	mux.HandleFunc("GET /download/{id}", downloadHandler(srv))
	mux.HandleFunc("GET /subtitles/{id}", subtitlesHandler(srv))
	mux.HandleFunc("GET /sub-proxy", subtitleProxyHandler(srv))
}
