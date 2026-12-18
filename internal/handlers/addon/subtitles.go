package addon

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"hiotakuv2/internal/handlers/stream"
	"hiotakuv2/internal/httputil"
	"hiotakuv2/internal/mapper"
	"hiotakuv2/internal/servercore"
)

// subtitlesHandler serves /subtitles/{type}/{id}.json (optional extras
// segment after the id is accepted and ignored).
func subtitlesHandler(srv *servercore.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		reqType := r.PathValue("type")
		rawID := r.PathValue("id")

		var subjectID string
		season, episode := 1, 1
		bareSeries := false
		if reqType == "series" {
			sid, s, e, ok := parseEpisodeID(rawID)
			if !ok {
				if tid, ok2 := parseTitleID(rawID); ok2 {
					sid = tid
					bareSeries = true
				} else {
					httputil.WriteJSON(w, http.StatusOK, map[string]any{"subtitles": []any{}})
					return
				}
			} else {
				subjectID = sid
				season, episode = s, e
			}
			if subjectID == "" {
				subjectID = sid
			}
		} else {
			sid, ok := parseTitleID(rawID)
			if !ok {
				httputil.WriteJSON(w, http.StatusOK, map[string]any{"subtitles": []any{}})
				return
			}
			subjectID = sid
		}

		sess := srv.Session(w, r)
		resolved, ok := stream.ResolveStream(sess.Client, subjectID, season, episode, "", "")
		if !ok && bareSeries {
			if s, e, found := stream.FirstAvailableEpisode(sess.Client, subjectID); found {
				season, episode = s, e
				resolved, ok = stream.ResolveStream(sess.Client, subjectID, season, episode, "", "")
			}
		}
		if !ok {
			httputil.WriteJSON(w, http.StatusOK, map[string]any{"subtitles": []any{}})
			return
		}

		subtitles := []any{}
		for _, item := range resolved.Subtitles {
			m, isMap := item.(map[string]any)
			if !isMap {
				continue
			}
			rawURL := mapper.Str(m["url"])
			if rawURL == "" {
				continue
			}
			lang := normalizeLang(mapper.Str(m["lan"]), mapper.Str(m["lanName"]))
			label := mapper.Str(m["lanName"])
			if label == "" {
				label = titleCaseLang(lang)
			}
			// Route through our CORS subtitle proxy so the app can fetch
			// the caption file without cross-origin restrictions.
			proxied := absoluteURL(r, "/sub-proxy?u="+url.QueryEscape(rawURL))
			subtitles = append(subtitles, map[string]any{
				"id":    fmt.Sprintf("mbox-sub-%s-%d-%d-%s", subjectID, season, episode, lang),
				"lang":  lang,
				"label": label,
				"url":   proxied,
			})
		}
		httputil.WriteJSON(w, http.StatusOK, map[string]any{"subtitles": subtitles})
	}
}

func normalizeLang(lan, lanName string) string {
	code := strings.ToLower(strings.TrimSpace(lan))
	switch code {
	case "en", "eng", "english":
		return "eng"
	case "hi", "hin", "hindi":
		return "hin"
	case "ja", "jpn", "japanese":
		return "jpn"
	}
	name := strings.ToLower(lanName)
	switch {
	case strings.Contains(name, "english"):
		return "eng"
	case strings.Contains(name, "hindi"):
		return "hin"
	case strings.Contains(name, "japanese"):
		return "jpn"
	}
	if len(code) == 3 {
		return code
	}
	if code != "" {
		return code
	}
	return "eng"
}

func titleCaseLang(lang string) string {
	switch lang {
	case "eng":
		return "English"
	case "hin":
		return "Hindi"
	case "jpn":
		return "Japanese"
	default:
		return lang
	}
}
