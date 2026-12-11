package runserver

import (
	"log"
	"net/http"

	"hiotakuv2/internal/config"
	"hiotakuv2/internal/router"
	"hiotakuv2/internal/servercore"
)

// Run loads config, builds the server and blocks serving HTTP.
// Shared by cmd/server/main.go and the root main.go (Render's default
// Go build command compiles the package in the repo root).
func Run() {
	cfg := config.Load()
	srv := servercore.NewServer(cfg)
	handler := router.New(srv)
	log.Printf("Hiotakuv2 (MovieBox Go API) listening on %s", cfg.Addr)
	if err := http.ListenAndServe(cfg.Addr, handler); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
