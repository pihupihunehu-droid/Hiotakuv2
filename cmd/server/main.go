package main

import (
	"log"
	"net/http"

	"hiotakuv2/internal/config"
	"hiotakuv2/internal/router"
	"hiotakuv2/internal/servercore"
)

func main() {
	cfg := config.Load()
	srv := servercore.NewServer(cfg)
	handler := router.New(srv)
	log.Printf("Hiotakuv2 (MovieBox Go API) listening on %s", cfg.Addr)
	if err := http.ListenAndServe(cfg.Addr, handler); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
