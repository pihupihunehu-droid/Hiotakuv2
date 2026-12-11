package addon

import (
	"net/http"
	"strings"

	"hiotakuv2/internal/servercore"
)

// Register wires the Hiotaku addon routes under both resource bases:
//
//   - https://<host>/addon/manifest.json          (base /addon)
//   - https://<host>/addon/moviebox.json          (base /addon/moviebox)
//   - https://<host>/addon/moviebox/manifest.json (conventional alias)
//
// A single subtree handler parses the path manually because ServeMux
// wildcards cannot carry a ".json" suffix.
func Register(mux *http.ServeMux, srv *servercore.Server) {
	mux.HandleFunc("/addon", installPageHandler(srv))
	mux.HandleFunc("/addon/", rootHandler(srv))
}

func rootHandler(srv *servercore.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rest := strings.TrimPrefix(r.URL.Path, "/addon/")
		rest = strings.TrimPrefix(rest, "moviebox/")
		// rest is now e.g. "catalog/series/featured.json",
		// "meta/series/mbox-123.json", "proxy/<token>/index.mpd",
		// "manifest.json" or "moviebox.json".

		if rest == "manifest.json" || rest == "moviebox.json" {
			manifestHandler(srv)(w, r)
			return
		}
		if strings.HasPrefix(rest, "proxy/") {
			parts := strings.SplitN(strings.TrimPrefix(rest, "proxy/"), "/", 2)
			if len(parts) == 2 && parts[0] != "" {
				r.SetPathValue("token", parts[0])
				r.SetPathValue("rest", parts[1])
				proxyHandler(srv)(w, r)
				return
			}
			http.NotFound(w, r)
			return
		}

		trimmed := strings.TrimSuffix(rest, ".json")
		segments := strings.Split(trimmed, "/")
		switch {
		case len(segments) == 3 && segments[0] == "catalog":
			r.SetPathValue("type", segments[1])
			r.SetPathValue("id", segments[2])
			catalogHandler(srv)(w, r)
		case len(segments) == 4 && segments[0] == "catalog":
			r.SetPathValue("type", segments[1])
			r.SetPathValue("id", segments[2])
			r.SetPathValue("extras", segments[3])
			catalogHandler(srv)(w, r)
		case len(segments) == 3 && segments[0] == "meta":
			r.SetPathValue("type", segments[1])
			r.SetPathValue("id", segments[2])
			metaHandler(srv)(w, r)
		case len(segments) == 3 && segments[0] == "stream":
			r.SetPathValue("type", segments[1])
			r.SetPathValue("id", segments[2])
			streamHandler(srv)(w, r)
		case len(segments) == 3 && segments[0] == "subtitles":
			r.SetPathValue("type", segments[1])
			r.SetPathValue("id", segments[2])
			subtitlesHandler(srv)(w, r)
		case len(segments) == 4 && segments[0] == "subtitles":
			r.SetPathValue("type", segments[1])
			r.SetPathValue("id", segments[2])
			r.SetPathValue("extras", segments[3])
			subtitlesHandler(srv)(w, r)
		default:
			http.NotFound(w, r)
		}
	}
}
