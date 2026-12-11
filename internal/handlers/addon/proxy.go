package addon

import (
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"sync"
	"time"

	"hiotakuv2/internal/httputil"
	"hiotakuv2/internal/servercore"
)

// Media proxy: the addon hands Hiotaku proxy URLs; this handler fetches
// the real upstream media server-side with the signed cookie/referer the
// CDN requires, so the player needs no custom headers. DASH manifests
// are served as-is (their segments are relative and resolve back here),
// HLS playlists get their absolute lines rewritten to proxy tokens, and
// MP4s are streamed through with Range support.

type proxyEntry struct {
	URL     string
	Cookie  string
	Referer string
	Created time.Time
}

type proxyStore struct {
	mu      sync.Mutex
	entries map[string]*proxyEntry
}

var store = &proxyStore{entries: map[string]*proxyEntry{}}

const proxyTokenTTL = 2 * time.Hour

var proxyHTTPClient = &http.Client{
	Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}},
}

func newProxyToken(e *proxyEntry) string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return ""
	}
	token := hex.EncodeToString(b[:])
	e.Created = time.Now()
	store.mu.Lock()
	store.entries[token] = e
	store.mu.Unlock()
	return token
}

func lookupProxyToken(token string) *proxyEntry {
	store.mu.Lock()
	defer store.mu.Unlock()
	entry, ok := store.entries[token]
	if !ok {
		return nil
	}
	if time.Since(entry.Created) > proxyTokenTTL {
		delete(store.entries, token)
		return nil
	}
	return entry
}

func dirOf(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return rawURL
	}
	parsed.RawQuery = ""
	parsed.Fragment = ""
	dir := path.Dir(parsed.Path)
	if !strings.HasSuffix(dir, "/") {
		dir += "/"
	}
	parsed.Path = dir
	return parsed.String()
}

func isManifestName(rest string) bool {
	rest = strings.ToLower(rest)
	return rest == "" || rest == "index.mpd" || rest == "index.m3u8" || strings.HasSuffix(rest, ".m3u8")
}

func proxyHandler(srv *servercore.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := r.PathValue("token")
		rest := r.PathValue("rest")
		entry := lookupProxyToken(token)
		if entry == nil {
			httputil.WriteDetail(w, http.StatusNotFound, "proxy token not found or expired")
			return
		}
		prefix := proxyPrefixFor(r)
		targetURL := entry.URL
		lowerEntry := strings.ToLower(entry.URL)
		isManifest := isManifestName(rest)
		if !isManifest {
			// Segment request: resolve against the upstream directory.
			targetURL = dirOf(entry.URL) + rest
			if r.URL.RawQuery != "" {
				targetURL += "?" + r.URL.RawQuery
			}
			_ = lowerEntry
		}

		req, err := http.NewRequestWithContext(r.Context(), "GET", targetURL, nil)
		if err != nil {
			httputil.WriteDetail(w, http.StatusBadGateway, "invalid upstream url")
			return
		}
		req.Header.Set("User-Agent", "ExoPlayerLib/2.19.1")
		if entry.Cookie != "" {
			req.Header.Set("Cookie", entry.Cookie)
		}
		if entry.Referer != "" {
			req.Header.Set("Referer", entry.Referer)
		} else if strings.Contains(strings.ToLower(targetURL), ".mpd") || strings.Contains(strings.ToLower(targetURL), ".m3u8") {
			req.Header.Set("Referer", "https://sportslive.wine")
		}
		if rangeHeader := r.Header.Get("Range"); rangeHeader != "" && !isManifest {
			req.Header.Set("Range", rangeHeader)
		}

		resp, err := proxyHTTPClient.Do(req)
		if err != nil {
			httputil.WriteDetail(w, http.StatusBadGateway, "upstream media fetch failed")
			return
		}
		defer resp.Body.Close()

		lowerTarget := strings.ToLower(targetURL)
		switch {
		case strings.Contains(lowerTarget, ".mpd") && isManifest:
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				httputil.WriteDetail(w, http.StatusBadGateway, "manifest read failed")
				return
			}
			text := rewriteDashManifest(string(body), entry, prefix, token)
			w.Header().Set("Content-Type", "application/dash+xml")
			w.WriteHeader(resp.StatusCode)
			_, _ = w.Write([]byte(text))
		case strings.Contains(lowerTarget, ".m3u8") && isManifest:
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				httputil.WriteDetail(w, http.StatusBadGateway, "playlist read failed")
				return
			}
			text := rewriteHLSPlaylist(string(body), entry, prefix)
			w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
			w.WriteHeader(resp.StatusCode)
			_, _ = w.Write([]byte(text))
		default:
			for _, h := range []string{"Content-Type", "Content-Length", "Content-Range", "Accept-Ranges"} {
				if v := resp.Header.Get(h); v != "" {
					w.Header().Set(h, v)
				}
			}
			w.WriteHeader(resp.StatusCode)
			_, _ = io.Copy(w, resp.Body)
		}
	}
}

// rewriteDashManifest points absolute BaseURL-style references at this
// proxy. Relative segment templates (the common case) are left alone and
// resolve back to /proxy/{token}/... automatically.
func rewriteDashManifest(text string, entry *proxyEntry, prefix, token string) string {
	dir := dirOf(entry.URL)
	proxyDir := prefix + "/proxy/" + token + "/"
	if strings.HasSuffix(dir, "/") {
		text = strings.ReplaceAll(text, dir, proxyDir)
		text = strings.ReplaceAll(text, strings.TrimSuffix(dir, "/"), strings.TrimSuffix(proxyDir, "/"))
	}
	return text
}

func rewriteHLSPlaylist(text string, entry *proxyEntry, prefix string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "#") {
			if idx := strings.Index(line, "URI=\""); idx >= 0 {
				start := idx + len("URI=\"")
				end := strings.Index(line[start:], "\"")
				if end > 0 {
					uri := line[start : start+end]
					if strings.HasPrefix(uri, "http") {
						lines[i] = line[:start] + absoluteTokenURL(entry, uri, prefix) + line[start+end:]
					}
				}
			}
			continue
		}
		if strings.HasPrefix(trimmed, "http") {
			lines[i] = absoluteTokenURL(entry, trimmed, prefix)
		}
		// Relative lines stay relative: they resolve under this token.
	}
	return strings.Join(lines, "\n")
}

func absoluteTokenURL(entry *proxyEntry, upstreamURL, prefix string) string {
	token := newProxyToken(&proxyEntry{URL: upstreamURL, Cookie: entry.Cookie, Referer: entry.Referer})
	name := "file"
	lower := strings.ToLower(upstreamURL)
	if strings.Contains(lower, ".m3u8") {
		name = "index.m3u8"
	}
	return prefix + "/proxy/" + token + "/" + name
}

// proxyPrefixFor returns the addon base path ("/addon" or "/addon/moviebox")
// for the current request, derived from the least prefix that routed here.
func proxyPrefixFor(r *http.Request) string {
	p := r.URL.Path
	if strings.HasPrefix(p, "/addon/moviebox/") {
		return "/addon/moviebox"
	}
	return "/addon"
}

func absoluteURL(r *http.Request, path string) string {
	scheme := "http"
	if proto := r.Header.Get("X-Forwarded-Proto"); proto == "https" || proto == "http" {
		scheme = proto
	} else if r.TLS != nil {
		scheme = "https"
	}
	return scheme + "://" + r.Host + path
}
