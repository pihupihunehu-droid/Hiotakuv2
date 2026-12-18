package addon

import (
	"net/http"
	"net/url"
	"strconv"

	"hiotakuv2/internal/httputil"
	"hiotakuv2/internal/mapper"
	"hiotakuv2/internal/servercore"
)

// catalogHandler serves /catalog/{type}/{catalogId}.json with optional
// extras segment: search=<query>&skip=<offset> (either order).
func catalogHandler(srv *servercore.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		catalogType := r.PathValue("type")
		catalogID := r.PathValue("id")
		if catalogType != "movie" && catalogType != "series" {
			httputil.WriteJSON(w, http.StatusOK, map[string]any{"metas": []any{}})
			return
		}

		search := ""
		skip := 0
		if extras := r.PathValue("extras"); extras != "" {
			values, err := url.ParseQuery(extras)
			if err == nil {
				search = values.Get("search")
				if n, err := strconv.Atoi(values.Get("skip")); err == nil {
					skip = n
				}
			}
		}
		if skip < 0 {
			skip = 0
		}

		sess := srv.Session(w, r)
		client := sess.Client

		var rawItems []any
		if search != "" {
			subjectType := 0
			page := skip/20 + 1
			res := client.Search(search, page, 20, subjectType)
			rawItems = mapper.ExtractItems(res, 0)
		} else {
			switch catalogID {
			case "featured", "all", "latest":
				tabID := 2 // movies
				if catalogType == "series" {
					tabID = 1
				}
				res := client.GetCategories(tabID, skip/40+1)
				rawItems = flattenSections(servercore.DataOf(res))
			case "anime":
				res := client.GetCategories(8, skip/40+1)
				rawItems = flattenSections(servercore.DataOf(res))
			case "trending":
				res := client.GetTrending()
				rawItems = mapper.ExtractItems(res, 0)
			default:
				httputil.WriteJSON(w, http.StatusOK, map[string]any{"metas": []any{}})
				return
			}
		}

		// Map + filter by requested type, then apply skip offset.
		mapped := []any{}
		for _, item := range rawItems {
			m, ok := item.(map[string]any)
			if !ok {
				continue
			}
			mi := mapper.MapItem(m)
			if typeForSubjectType(mi["subjectType"]) != catalogType {
				continue
			}
			sid := mapper.Str(mi["subjectId"])
			if sid == "" || sid == "0" {
				continue
			}
			mapped = append(mapped, toMetaPreview(titleID(sid), catalogType, mi))
		}
		if skip > 0 {
			if skip >= len(mapped) {
				// For search we fetched a single upstream page; a skip
				// beyond it means no more items for this client.
				mapped = []any{}
			} else {
				mapped = mapped[skip:]
			}
		}
		if len(mapped) > 20 {
			mapped = mapped[:20]
		}
		httputil.WriteJSON(w, http.StatusOK, map[string]any{"metas": mapped})
	}
}

func flattenSections(data map[string]any) []any {
	sections := mapper.FormatTabSections(servercore.ListOf(data, "list", "items", "subjects"))
	items := []any{}
	for _, section := range sections {
		if sm, ok := section.(map[string]any); ok {
			if list, ok := sm["items"].([]any); ok {
				items = append(items, list...)
			}
		}
	}
	return items
}

func toMetaPreview(id, catalogType string, mi map[string]any) map[string]any {
	poster := mapper.Str(mi["poster"])
	preview := map[string]any{
		"id":          id,
		"type":        catalogType,
		"name":        mapper.Str(mi["title"]),
		"poster":      poster,
		"background":  poster,
		"description": mapper.Str(mi["description"]),
	}
	if year := mapper.Str(mi["releaseTime"]); year != "" && year != "N/A" {
		preview["releaseInfo"] = year
	}
	return preview
}
