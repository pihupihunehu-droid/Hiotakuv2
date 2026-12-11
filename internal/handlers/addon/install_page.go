package addon

import (
	"net/http"
	"net/url"

	"hiotakuv2/internal/servercore"
)

// installPageHandler serves a tiny page with the Hiotaku install button
// (hiotaku:// deep link) and a copy-manifest-link action.
func installPageHandler(srv *servercore.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		manifestURL := absoluteURL(r, "/addon/moviebox.json")
		deepLink := "hiotaku://addon/install?url=" + url.QueryEscape(manifestURL)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`<!doctype html>
<html lang="en"><head><meta charset="utf-8">
<title>HiotakuV2 addon for Hiotaku</title>
<meta name="viewport" content="width=device-width, initial-scale=1">
<style>
body{font-family:system-ui,sans-serif;background:#0b0b12;color:#f2f2f5;margin:0;display:flex;min-height:100vh;align-items:center;justify-content:center}
.card{background:#151522;border:1px solid #26263a;border-radius:16px;padding:28px;max-width:420px;width:92%;text-align:center}
h1{margin:0 0 8px;font-size:22px}p{color:#9a9ab0;font-size:14px;line-height:1.5}
a.btn{display:block;background:#6c5cff;color:#fff;text-decoration:none;font-weight:600;padding:12px;border-radius:10px;margin:16px 0 10px}
button{background:#1d1d2e;color:#d6d6e8;border:1px solid #34344a;padding:10px 14px;border-radius:10px;cursor:pointer;width:100%}
code{display:block;background:#0e0e18;border-radius:8px;padding:10px;font-size:12px;word-break:break-all;margin-top:14px;color:#8f8fb0}
</style></head><body><div class="card">
<h1>HiotakuV2</h1>
<p>Movies, series and anime catalogue for Hiotaku — Hindi dubs and subtitles included.</p>
<a class="btn" id="install" href="` + deepLink + `">Install in Hiotaku</a>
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
