package root

import (
	"net/http"

	"hiotakuv2/internal/httputil"
	"hiotakuv2/internal/servercore"
)

// Register wires the root and health routes.
func Register(mux *http.ServeMux, srv *servercore.Server) {
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		httputil.WriteJSON(w, http.StatusOK, map[string]any{"status": "ok", "service": "hiotakuv2"})
	})
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		httputil.WriteJSON(w, http.StatusOK, map[string]any{"status": "ok"})
	})
}
