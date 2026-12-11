package mapper

import "strings"

// MapActor normalises one staff/actor entry.
func MapActor(actor map[string]any) map[string]any {
	avatar := ""
	for _, k := range []string{"avatarUrl", "avatar", "photo", "poster"} {
		if s := Str(actor[k]); s != "" {
			avatar = s
			break
		}
	}
	if m, ok := actor["avatar"].(map[string]any); ok {
		avatar = Str(m["url"])
	}
	if strings.HasPrefix(avatar, "//") {
		avatar = "https:" + avatar
	}
	name := firstStr(actor, "name", "actorName")
	if name == "" {
		name = "Unknown"
	}
	role := firstStr(actor, "character", "role")
	if role == "" {
		role = "Cast"
	}
	return map[string]any{"name": name, "role": role, "avatar": avatar}
}

// MapRoom normalises one community/room entry.
func MapRoom(src map[string]any) map[string]any {
	id := Str(firstTruthy(src, "groupId", "id"))
	name := firstStr(src, "name")
	if name == "" {
		name = "Community Room"
	}
	avatar := ""
	if cover, ok := src["cover"].(map[string]any); ok {
		avatar = Str(cover["url"])
	} else {
		avatar = Str(src["avatar"])
	}
	description := Str(src["description"])
	var members any = 0
	if v := src["userCount"]; v != nil {
		members = v
	}
	var posts any = 0
	if v := src["postCount"]; v != nil {
		posts = v
	}
	var tags any = []any{}
	if v := src["tags"]; v != nil {
		tags = v
	}
	return map[string]any{
		"id":          id,
		"name":        name,
		"title":       name,
		"avatar":      avatar,
		"description": description,
		"members":     members,
		"posts":       posts,
		"tags":        tags,
	}
}
