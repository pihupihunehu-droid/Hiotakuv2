package hentaitv

import (
	"net/http"
	"net/url"
	"strings"

	htv "hiotakuv2/internal/hentaitv"
)

// Register wires the HentaiTV Hiotaku addon routes:
//
//   - /addon/hentaitv.json          (manifest, base /addon/hentaitv)
//   - /addon/hentaitv/manifest.json (conventional alias)
//   - /addon/hentaitv/<resource>/...
func Register(mux *http.ServeMux, client *htv.Client) {
	mux.HandleFunc("GET /addon/hentaitv", installPageHandler())
	mux.HandleFunc("GET /addon/hentaitv.json", manifestHandler())
	mux.HandleFunc("GET /addon/hentaitv/", rootHandler(client))
}

func rootHandler(client *htv.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rest := strings.TrimPrefix(r.URL.Path, "/addon/hentaitv/")
		if rest == "manifest.json" || rest == "" {
			manifestHandler()(w, r)
			return
		}
		trimmed := strings.TrimSuffix(rest, ".json")
		segments := strings.Split(trimmed, "/")
		switch {
		case len(segments) == 3 && segments[0] == "catalog":
			r.SetPathValue("type", segments[1])
			r.SetPathValue("id", segments[2])
			catalogHandler(client)(w, r)
		case len(segments) == 4 && segments[0] == "catalog":
			r.SetPathValue("type", segments[1])
			r.SetPathValue("id", segments[2])
			r.SetPathValue("extras", segments[3])
			catalogHandler(client)(w, r)
		case len(segments) == 3 && segments[0] == "meta":
			r.SetPathValue("type", segments[1])
			r.SetPathValue("id", segments[2])
			metaHandler(client)(w, r)
		case len(segments) == 3 && segments[0] == "stream":
			r.SetPathValue("type", segments[1])
			r.SetPathValue("id", segments[2])
			streamHandler(client)(w, r)
		case len(segments) == 3 && segments[0] == "subtitles":
			r.SetPathValue("type", segments[1])
			r.SetPathValue("id", segments[2])
			subtitlesHandler(client)(w, r)
		case len(segments) == 4 && segments[0] == "subtitles":
			r.SetPathValue("type", segments[1])
			r.SetPathValue("id", segments[2])
			r.SetPathValue("extras", segments[3])
			subtitlesHandler(client)(w, r)
		default:
			http.NotFound(w, r)
		}
	}
}

func installPageHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scheme := "http"
		if proto := r.Header.Get("X-Forwarded-Proto"); proto == "https" || proto == "http" {
			scheme = proto
		} else if r.TLS != nil {
			scheme = "https"
		}
		manifestURL := scheme + "://" + r.Host + "/addon/hentaitv.json"
		deepLink := "hiotaku://addon/install?url=" + url.QueryEscape(manifestURL)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<!doctype html>
<html lang="en"><head><meta charset="utf-8">
<title>HentaiTV addon for Hiotaku</title>
<meta name="viewport" content="width=device-width, initial-scale=1">
<style>
body{font-family:system-ui,sans-serif;background:#0b0b12;color:#f2f2f5;margin:0;display:flex;min-height:100vh;align-items:center;justify-content:center}
.card{background:#151522;border:1px solid #26263a;border-radius:16px;padding:28px;max-width:420px;width:92%;text-align:center}
h1{margin:0 0 8px;font-size:22px}p{color:#9a9ab0;font-size:14px;line-height:1.5}
a.btn{display:block;background:#6c5cff;color:#fff;text-decoration:none;font-weight:600;padding:12px;border-radius:10px;margin:16px 0 10px}
button{background:#1d1d2e;color:#d6d6e8;border:1px solid #34344a;padding:10px 14px;border-radius:10px;cursor:pointer;width:100%}
code{display:block;background:#0e0e18;border-radius:8px;padding:10px;font-size:12px;word-break:break-all;margin-top:14px;color:#8f8fb0}
</style></head><body><div class="card">
<h1>HentaiTV</h1>
<p>HentaiTV addon for Hiotaku — direct API catalog, episodes, streams and subtitles.</p>
<a class="btn" href="` + deepLink + `">Install in Hiotaku</a>
<button id="copy" type="button">Copy manifest link</button>
<code id="manifest">` + manifestURL + `</code>
<script>
document.getElementById('copy').addEventListener('click', async function () {
  var url = document.getElementById('manifest').textContent.trim();
  try { await navigator.clipboard.writeText(url); this.textContent = 'Copied!'; }
  catch (e) { this.textContent = url; }
});
</script>
</div></body></html>`))
	}
}
