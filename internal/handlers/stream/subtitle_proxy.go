package stream

import (
	"crypto/tls"
	"io"
	"net/http"

	"hiotakuv2/internal/httputil"
	"hiotakuv2/internal/servercore"
)

// GET /sub-proxy?u=... (or ?url=...) — proxies external subtitles to bypass CORS.
func subtitleProxyHandler(srv *servercore.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u := r.URL.Query().Get("u")
		if u == "" {
			u = r.URL.Query().Get("url")
		}
		if u == "" {
			httputil.WriteValidationError(w, "query", "u", "Field required", "missing")
			return
		}
		req, err := http.NewRequest("GET", u, nil)
		if err != nil {
			httputil.WriteDetail(w, http.StatusBadGateway, "Invalid subtitle URL")
			return
		}
		req.Header.Set("User-Agent", "ExoPlayerLib/2.18.7")
		client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
		resp, err := client.Do(req)
		if err != nil {
			httputil.WriteDetail(w, http.StatusBadGateway, "Subtitle fetch failed")
			return
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			httputil.WriteDetail(w, http.StatusBadGateway, "Subtitle read failed")
			return
		}
		w.Header().Set("Content-Type", "text/vtt")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.WriteHeader(resp.StatusCode)
		_, _ = w.Write(body)
	}
}
