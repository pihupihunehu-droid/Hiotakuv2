package root

import (
	"net"
	"net/http"
	"time"

	"hiotakuv2/internal/httputil"
	"hiotakuv2/internal/moviebox"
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
	mux.HandleFunc("GET /diagup", diagUpstreamHandler)
}

// diagUpstreamHandler is a TEMPORARY diagnostic: fresh guest login result,
// DNS resolution for the host pool, and one raw upstream detail call.
func diagUpstreamHandler(w http.ResponseWriter, r *http.Request) {
	out := map[string]any{}

	dns := map[string]any{}
	for _, host := range moviebox.HostPool {
		name := host
		if parsed := parseHost(name); parsed != "" {
			name = parsed
		}
		if addrs, err := net.DefaultResolver.LookupHost(r.Context(), name); err == nil {
			dns[name] = addrs
		} else {
			dns[name] = "ERR: " + err.Error()
		}
	}
	out["dns"] = dns

	auth := moviebox.NewAuthState()
	client := moviebox.NewClient(auth)
	start := time.Now()
	loginRes := client.VisitorLogin()
	out["visitor_login"] = map[string]any{
		"status":  loginRes["status"],
		"message": loginRes["message"],
		"took_ms": time.Since(start).Milliseconds(),
		"uid":     auth.UserID(),
	}

	detRes := client.GetMovieDetail("7522018400437502256")
	out["detail_code"] = detRes["code"]
	out["detail_msg"] = detRes["msg"]
	if data, ok := detRes["data"].(map[string]any); ok {
		out["detail_title"] = data["title"]
	}
	out["token_len"] = len(auth.Token())
	httputil.WriteJSON(w, http.StatusOK, out)
}

func parseHost(raw string) string {
	// strip scheme
	s := raw
	for i := 0; i+2 < len(s); i++ {
		if s[i] == ':' && s[i+1] == '/' && s[i+2] == '/' {
			s = s[i+3:]
			break
		}
	}
	return s
}
