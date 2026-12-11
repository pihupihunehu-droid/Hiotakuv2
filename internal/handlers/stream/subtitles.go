package stream

import (
	"net/http"

	"hiotakuv2/internal/httputil"
	"hiotakuv2/internal/mapper"
	"hiotakuv2/internal/moviebox"
	"hiotakuv2/internal/servercore"
)

// GET /subtitles/{id} — external caption tracks for a title.
func subtitlesHandler(srv *servercore.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		subjectID := r.PathValue("id")
		episode, ok := httputil.QueryInt(w, r, "ep", 1)
		if !ok {
			return
		}
		if _, present := r.URL.Query()["se"]; present {
			if _, ok := httputil.QueryInt(w, r, "se", 1); !ok {
				return
			}
		}
		sess := srv.Session(w, r)
		client := sess.Client

		resourceID := subjectID
		detRes := client.Request("GET", "/wefeed-mobile-bff/subject-api/get", map[string]any{"subjectId": subjectID}, nil, moviebox.RequestOptions{Headers: captionHeaders})
		if detectors := slist(servercore.DataOf(detRes), "resourceDetectors"); len(detectors) > 0 {
			if dm := smap(detectors[0]); dm != nil && mapper.Str(dm["resourceId"]) != "" {
				resourceID = mapper.Str(dm["resourceId"])
			}
		}

		res := client.Request("GET", "/wefeed-mobile-bff/subject-api/get-ext-captions", map[string]any{
			"resourceId": resourceID, "subjectId": subjectID, "episode": episode,
		}, nil, moviebox.RequestOptions{Headers: captionHeaders})
		data := servercore.DataOf(res)
		list := append(slist(data, "extCaptions"), []any(nil)...)
		if len(list) == 0 {
			list = slist(data, "list")
		}
		if list == nil {
			list = []any{}
		}
		httputil.WriteJSON(w, http.StatusOK, map[string]any{"code": 0, "data": map[string]any{"list": list}})
	}
}
