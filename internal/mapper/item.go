package mapper

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// Helpers for working with the loosely-typed upstream JSON maps.

func asMap(v any) (map[string]any, bool) {
	m, ok := v.(map[string]any)
	return m, ok
}

func asList(v any) ([]any, bool) {
	l, ok := v.([]any)
	return l, ok
}

// Str renders a value as a string the Python way (ids keep full precision).
func Str(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case json.Number:
		return t.String()
	case float64:
		if t == float64(int64(t)) {
			return strconv.FormatInt(int64(t), 10)
		}
		return strconv.FormatFloat(t, 'f', -1, 64)
	case bool:
		if t {
			return "True"
		}
		return "False"
	default:
		return fmt.Sprintf("%v", t)
	}
}

func firstStr(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			if s := Str(v); s != "" {
				return s
			}
		}
	}
	return ""
}

func isEmptyValue(v any) bool {
	switch t := v.(type) {
	case nil:
		return true
	case string:
		return t == ""
	case json.Number:
		return t.String() == "" || t.String() == "0"
	case float64:
		return t == 0
	case bool:
		return !t
	case []any:
		return len(t) == 0
	case map[string]any:
		return len(t) == 0
	default:
		return false
	}
}

func firstTruthy(m map[string]any, keys ...string) any {
	for _, k := range keys {
		if v, ok := m[k]; ok && !isEmptyValue(v) {
			return v
		}
	}
	return nil
}

func equalsOne(v any) bool {
	switch t := v.(type) {
	case bool:
		return t
	case json.Number:
		return t.String() == "1"
	case float64:
		return t == 1
	case int:
		return t == 1
	case string:
		return t == "1"
	default:
		return false
	}
}

func deepLinkParam(link, marker string) string {
	idx := strings.Index(link, marker)
	if idx < 0 {
		return ""
	}
	rest := link[idx+len(marker):]
	if amp := strings.Index(rest, "&"); amp >= 0 {
		rest = rest[:amp]
	}
	return rest
}

// MapItem normalises one upstream subject into the API response shape.
func MapItem(src map[string]any) map[string]any {
	item := src
	if subj, ok := asMap(src["subject"]); ok {
		item = subj
	}

	sid := Str(firstTruthy(item, "subjectId", "id"))
	title := firstStr(item, "title", "name", "subjectName", "subject_name", "categoryName", "content",
		"keyword", "keywordName", "itemName", "show_name", "showTitle", "titleName", "title_en",
		"tag", "label", "extra", "subtitle", "tabName", "tab_name", "searchName", "promotionName")
	if title == "" {
		title = firstStr(src, "title", "name", "content", "label")
	}

	dlink := Str(firstTruthy(item, "deepLink"))
	if dlink == "" {
		dlink = Str(src["deepLink"])
	}
	actionType := "movie"
	var categoryID any
	if dlink != "" {
		switch {
		case strings.Contains(dlink, "/home/category"):
			actionType = "category"
			if strings.Contains(dlink, "categoryType=") {
				categoryID = deepLinkParam(dlink, "categoryType=")
				if sid == "" || sid == "0" {
					sid = categoryID.(string)
				}
			}
		case strings.Contains(dlink, "/playlist/detail"):
			actionType = "playlist"
			if strings.Contains(dlink, "playlistId=") {
				if sid == "" || sid == "0" {
					sid = deepLinkParam(dlink, "playlistId=")
				}
			}
		case strings.Contains(dlink, "/movie/detail"):
			actionType = "movie"
			if strings.Contains(dlink, "subjectId=") {
				if sid == "" || sid == "0" {
					sid = deepLinkParam(dlink, "subjectId=")
				}
			}
		case strings.Contains(dlink, "/actor/"):
			actionType = "actor"
			if strings.Contains(dlink, "actorId=") {
				if sid == "" || sid == "0" {
					sid = deepLinkParam(dlink, "actorId=")
				}
			}
		case strings.Contains(dlink, "/post/") || strings.Contains(dlink, "detailVideo"):
			actionType = "post"
			if strings.Contains(dlink, "id=") {
				if sid == "" || sid == "0" {
					sid = deepLinkParam(dlink, "id=")
				}
			}
		}
	}
	if title == "" {
		title = "Unknown"
	}

	posterURL := imageFrom(item, "poster")
	if posterURL == "" {
		posterURL = imageFrom(item, "cover")
	}
	if posterURL == "" {
		imgTerms := []string{"image", "img", "thumb", "thumbnail", "poster", "cover", "icon", "banner", "pic", "picture"}
		for _, term := range imgTerms {
			v, ok := item[term]
			if !ok {
				continue
			}
			if m, isMap := asMap(v); isMap {
				if u := Str(m["url"]); u != "" {
					posterURL = u
					break
				}
			} else if s, isStr := v.(string); isStr && (strings.HasPrefix(s, "http") || strings.HasPrefix(s, "//")) {
				posterURL = s
				break
			}
		}
	}
	if posterURL == "" {
		for k, v := range item {
			lower := strings.ToLower(k)
			matched := false
			for _, term := range []string{"image", "img", "thumb", "thumbnail", "poster", "cover", "icon", "banner", "pic", "picture"} {
				if strings.Contains(lower, term) {
					matched = true
					break
				}
			}
			if matched {
				if s, isStr := v.(string); isStr && (strings.HasPrefix(s, "http") || strings.HasPrefix(s, "//")) {
					posterURL = s
					break
				}
			}
		}
	}
	if posterURL == "" {
		hp := firstTruthy(item, "horizontalPoster", "horizontalCover")
		posterURL = imageFromValue(hp)
	}
	if posterURL == "" {
		if banner, ok := asMap(item["banner"]); ok {
			if img, ok := asMap(banner["image"]); ok {
				posterURL = Str(img["url"])
			}
			if posterURL == "" {
				posterURL = Str(banner["url"])
			}
		}
	}
	if strings.HasPrefix(posterURL, "//") {
		posterURL = "https:" + posterURL
	}

	score := firstTruthy(item, "imdbRatingValue", "imdbRate", "starRating", "score")
	scoreStr := "N/A"
	if score != nil {
		scoreStr = Str(score)
	}

	releaseDate := Str(firstTruthy(item, "releaseDate", "releaseTime", "year"))
	displayYear := "N/A"
	if len(releaseDate) >= 4 {
		displayYear = releaseDate[:4]
	}

	var runtime any
	if rv, ok := item["duration"]; ok && !isEmptyValue(rv) {
		runtime = rv
	} else if rv, ok := item["runtime"]; ok && !isEmptyValue(rv) {
		runtime = rv
	} else if rv, ok := item["minute"]; ok && !isEmptyValue(rv) {
		runtime = rv
	}
	if n, isNumber := runtime.(json.Number); isNumber {
		if iv, err := n.Int64(); err == nil {
			runtime = fmt.Sprintf("%dm", iv)
		}
	} else if iv, isFloat := runtime.(float64); isFloat {
		runtime = fmt.Sprintf("%dm", int64(iv))
	}

	subjectType := firstTruthy(item, "subjectType", "type", "subject_type")
	if subjectType == nil {
		if !isEmptyValue(item["episodeCount"]) || !isEmptyValue(item["seasonCount"]) {
			subjectType = 2
		} else {
			subjectType = 1
		}
	}

	likeStatus := 0
	for _, k := range []string{"isFavorite", "is_favorite", "fav", "is_fav", "isLike", "is_like", "wantToSee", "likeStatus", "collected", "isCollect", "collectedStatus"} {
		if equalsOne(item[k]) {
			likeStatus = 1
			break
		}
	}
	if likeStatus == 0 && Str(item["likeType"]) == "1" {
		likeStatus = 1
	}

	var streamURL any
	if playURL, ok := asMap(item["playUrl"]); ok {
		streamURL = playURL["playUrl"]
	}

	var items any = []any{}
	if v, ok := item["items"]; ok && v != nil {
		items = v
	}
	var isCollection any = false
	if v, ok := item["isCollection"]; ok && v != nil {
		isCollection = v
	}
	description := ""
	if v, ok := item["description"]; ok && v != nil {
		description = Str(v)
	}

	return map[string]any{
		"subjectId":    sid,
		"id":           sid,
		"title":        title,
		"cover":        posterURL,
		"poster":       posterURL,
		"score":        scoreStr,
		"releaseTime":  displayYear,
		"subjectType":  subjectType,
		"runtime":      runtime,
		"season":       item["season"],
		"episode":      firstTruthy(item, "episode", "ep"),
		"seeTime":      item["seeTime"],
		"seenStatus":   item["seenStatus"],
		"likeStatus":   likeStatus,
		"description":  description,
		"actionType":   actionType,
		"categoryId":   categoryID,
		"deepLink":     dlink,
		"isPost":       actionType == "post",
		"streamUrl":    streamURL,
		"isCollection": isCollection,
		"items":        items,
	}
}

func imageFrom(m map[string]any, key string) string {
	v, ok := m[key]
	if !ok {
		return ""
	}
	return imageFromValue(v)
}

func imageFromValue(v any) string {
	if mm, ok := asMap(v); ok {
		return Str(mm["url"])
	}
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
