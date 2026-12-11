package detail

import (
	"net/http"

	"hiotakuv2/internal/httputil"
	"hiotakuv2/internal/mapper"
	"hiotakuv2/internal/moviebox"
	"hiotakuv2/internal/servercore"
)

// GET /detail/{id} — title detail, with community-post and collection
// fallbacks when the plain detail lookup has no title.
func detailHandler(srv *servercore.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		subjectID := r.PathValue("id")
		sess := srv.Session(w, r)
		client := sess.Client

		res := client.GetMovieDetail(subjectID)
		data := servercore.DataOf(res)

		isCollection := false
		var collectionItems []any

		hasTitle := func(m map[string]any) bool {
			return mapper.Str(m["title"]) != "" || mapper.Str(m["name"]) != ""
		}

		if len(data) == 0 || !hasTitle(data) {
			data = tryPostDetail(client, subjectID, data)
		}
		if len(data) == 0 || !hasTitle(data) {
			if synthesized, items, ok := tryCollectionDetail(client, subjectID); ok {
				data = synthesized
				collectionItems = items
				isCollection = true
			}
		}

		if len(data) == 0 {
			httputil.WriteJSON(w, http.StatusOK, map[string]any{"code": 1, "msg": "Not found"})
			return
		}

		// Favourite sync: cloud watchlist wins over a stale detail payload.
		if !sess.Auth.IsGuestMode() {
			wlRes := client.GetWatchlist(1, 50)
			wlData := servercore.DataOf(wlRes)
			for _, item := range servercore.ListOf(wlData, "items", "list") {
				m, ok := item.(map[string]any)
				if !ok {
					continue
				}
				id := mapper.Str(m["subject_id"])
				if id == "" {
					id = mapper.Str(m["id"])
				}
				if id == "" {
					id = mapper.Str(m["subjectId"])
				}
				if id == subjectID {
					data["isFavorite"] = 1
					break
				}
			}
		}

		for _, field := range []string{"isFavorite", "is_favorite", "fav", "is_fav", "collected", "isLike", "wantToSee", "likeStatus"} {
			if v, inRes := res[field]; inRes {
				if _, inData := data[field]; !inData {
					data[field] = v
				}
			}
		}

		postCount := "0"
		countRes := client.Request("GET", "/wefeed-mobile-bff/post/count/subject", map[string]any{"subjectId": subjectID}, nil, moviebox.RequestOptions{})
		if countData := servercore.DataOf(countRes); mapper.Str(countData["count"]) != "" {
			postCount = mapper.Str(countData["count"])
		}
		data["postCount"] = postCount

		mapped := mapper.MapItem(data)
		mapped["postCount"] = postCount
		mapped["isCollection"] = isCollection

		if data["isPost"] == true {
			mapped["isPost"] = true
			mapped["streamUrl"] = data["streamUrl"]
			mapped["source"] = data["source"]
		}

		if isCollection && collectionItems != nil {
			itemsOut := collectionItems
			if len(itemsOut) > 24 {
				itemsOut = itemsOut[:24]
			}
			mapped["collectionItems"] = itemsOut
			if mapper.Str(mapped["poster"]) == "" && len(itemsOut) > 0 {
				if first, ok := itemsOut[0].(map[string]any); ok {
					mapped["poster"] = first["poster"]
					mapped["cover"] = first["cover"]
				}
			}
		}

		rawCast := servercore.ListOf(data, "staffList", "actorList")
		cast := []any{}
		for _, member := range rawCast {
			if m, ok := member.(map[string]any); ok {
				cast = append(cast, mapper.MapActor(m))
			}
		}
		mapped["cast"] = cast
		mapped["languages"] = fetchLanguages(client, subjectID, data)

		httputil.WriteJSON(w, http.StatusOK, map[string]any{"code": 0, "data": mapped})
	}
}

func tryPostDetail(client *moviebox.Client, subjectID string, current map[string]any) map[string]any {
	res := client.Request("GET", "/wefeed-mobile-bff/post/get", map[string]any{"postId": subjectID}, nil, moviebox.RequestOptions{})
	postData := servercore.DataOf(res)
	if len(postData) == 0 || mapper.Str(postData["postId"]) == "" {
		return current
	}
	videoURL := ""
	if media, ok := postData["media"].(map[string]any); ok {
		if media["mediaType"] == "VIDEO" {
			if videos, ok := media["video"].([]any); ok && len(videos) > 0 {
				if first, ok := videos[0].(map[string]any); ok {
					videoURL = mapper.Str(first["url"])
					if videoURL == "" {
						videoURL = mapper.Str(first["playUrl"])
					}
				}
			} else if mapper.Str(media["url"]) != "" {
				videoURL = mapper.Str(media["url"])
			}
		}
	}
	var poster any
	if media, ok := postData["media"].(map[string]any); ok {
		if cover, ok := media["cover"].(map[string]any); ok {
			poster = cover["url"]
		}
	}
	source := "User"
	if user, ok := postData["user"].(map[string]any); ok && mapper.Str(user["nickname"]) != "" {
		source = "@" + mapper.Str(user["nickname"])
	}
	description := mapper.Str(postData["content"])
	if description == "" {
		description = mapper.Str(postData["text"])
	}
	return map[string]any{
		"subjectId":   subjectID,
		"title":       "Community Post",
		"description": description,
		"isPost":      true,
		"streamUrl":   videoURL,
		"poster":      poster,
		"source":      source,
	}
}

func tryCollectionDetail(client *moviebox.Client, subjectID string) (map[string]any, []any, bool) {
	res := client.Request("POST", "/wefeed-mobile-bff/subject-api/genre-top", nil, map[string]any{
		"type": subjectID, "page": 1, "perPage": 50,
	}, moviebox.RequestOptions{})
	catData := servercore.DataOf(res)
	items := servercore.ListOf(catData, "list", "items", "subjects")
	mappedItems := []any{}
	for _, item := range items {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if info, ok := m["info"].(map[string]any); ok && len(info) > 0 {
			mappedItems = append(mappedItems, mapper.MapItem(info))
		} else {
			mappedItems = append(mappedItems, mapper.MapItem(m))
		}
	}
	if len(mappedItems) == 0 {
		return nil, nil, false
	}
	desc := mapper.Str(catData["desc"])
	if desc == "" {
		desc = "Curated Collection"
	}
	synthesized := map[string]any{
		"subjectId":    subjectID,
		"title":        desc,
		"isCollection": true,
		"items":        mappedItems,
	}
	return synthesized, mappedItems, true
}

func fetchLanguages(client *moviebox.Client, subjectID string, data map[string]any) []any {
	languages := []any{}
	if dubs, ok := data["dubs"].([]any); ok {
		for _, dub := range dubs {
			dm, ok := dub.(map[string]any)
			if !ok {
				continue
			}
			name := mapper.Str(dm["lanName"])
			if name == "" {
				name = "Custom Dub"
			}
			languages = append(languages, map[string]any{
				"id": nil, "subjectId": dm["subjectId"], "name": name, "type": "dub",
			})
		}
	}
	detRes := client.Request("GET", "/wefeed-mobile-bff/subject-api/get", map[string]any{"subjectId": subjectID}, nil, moviebox.RequestOptions{})
	detData := servercore.DataOf(detRes)
	if detectors, ok := detData["resourceDetectors"].([]any); ok {
		for _, det := range detectors {
			dm, ok := det.(map[string]any)
			if !ok {
				continue
			}
			name := mapper.Str(dm["name"])
			if name == "" {
				name = "Resource"
			}
			languages = append(languages, map[string]any{
				"id": dm["resourceId"], "subjectId": subjectID, "name": name, "type": "resource",
			})
		}
	}
	return languages
}
