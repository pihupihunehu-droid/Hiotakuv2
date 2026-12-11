package config

import (
	"os"
	"sort"
	"strings"
)

// Config holds runtime settings loaded from the environment.
type Config struct {
	Addr           string
	AllowedOrigins []string
}

// Load reads configuration from environment variables.
//
// PORT / HOST / ADDR control the listen address (default 0.0.0.0:8000).
// CORS_ORIGINS and FRONTEND_URL (comma separated) extend the CORS allow
// list on top of the local dashboard origins.
func Load() Config {
	addr := os.Getenv("ADDR")
	if addr == "" {
		host := os.Getenv("HOST")
		if host == "" {
			host = "0.0.0.0"
		}
		port := os.Getenv("PORT")
		if port == "" {
			port = "8000"
		}
		addr = host + ":" + port
	}

	seen := map[string]bool{}
	var origins []string
	add := func(list string) {
		for _, o := range strings.Split(list, ",") {
			o = strings.TrimSpace(o)
			if o != "" && !seen[o] {
				seen[o] = true
				origins = append(origins, o)
			}
		}
	}
	add(os.Getenv("CORS_ORIGINS"))
	add(os.Getenv("FRONTEND_URL"))
	add("http://localhost:3000,http://localhost:3001,http://127.0.0.1:3000,http://127.0.0.1:3001")
	sort.Strings(origins)

	return Config{Addr: addr, AllowedOrigins: origins}
}
