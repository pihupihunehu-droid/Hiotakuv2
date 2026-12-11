package mapper

// ExtractItems flattens the different envelopes returned by MovieBox
// regions into a flat list of content items.
func ExtractItems(value any, depth int) []any {
	if value == nil || depth > 6 {
		return nil
	}
	if list, ok := value.([]any); ok {
		var flattened []any
		for _, item := range list {
			if m, isMap := item.(map[string]any); isMap {
				hasNested := false
				for _, k := range []string{"items", "list", "subjects", "movieList", "data"} {
					if _, isList := m[k].([]any); isList {
						hasNested = true
						break
					}
					if _, isDict := m[k].(map[string]any); isDict {
						hasNested = true
						break
					}
				}
				if hasNested {
					var nested any
					for _, k := range []string{"items", "list", "subjects", "movieList", "data"} {
						if m[k] != nil {
							nested = m[k]
							break
						}
					}
					extracted := ExtractItems(nested, depth+1)
					if len(extracted) == 0 {
						flattened = append(flattened, item)
					} else {
						flattened = append(flattened, extracted...)
					}
					continue
				}
			}
			flattened = append(flattened, item)
		}
		return flattened
	}
	if m, ok := value.(map[string]any); ok {
		for _, key := range []string{"items", "list", "subjects", "movieList", "results", "data"} {
			if v, exists := m[key]; exists {
				items := ExtractItems(v, depth+1)
				if len(items) > 0 {
					return items
				}
			}
		}
	}
	return nil
}

// FormatTabSections groups tab-operating rows into titled sections.
func FormatTabSections(items []any) []any {
	isDirectMovies := true
	for _, row := range items {
		if m, ok := row.(map[string]any); ok {
			for _, k := range []string{"list", "items", "subjects", "movieList", "customData", "banner"} {
				if !isEmptyValue(m[k]) {
					isDirectMovies = false
					break
				}
			}
			if !isDirectMovies {
				break
			}
		}
	}
	if isDirectMovies && len(items) > 0 {
		var mapped []any
		for _, row := range items {
			m, ok := row.(map[string]any)
			if !ok {
				continue
			}
			if Str(firstTruthy(m, "subjectId", "id")) != "" {
				mapped = append(mapped, MapItem(m))
			}
		}
		if len(mapped) > 0 {
			return []any{map[string]any{"title": "Content", "items": mapped}}
		}
	}

	var sections []any
	for _, row := range items {
		m, ok := row.(map[string]any)
		if !ok {
			continue
		}
		title := firstStr(m, "title", "name")
		if title == "" {
			title = "Section"
		}

		var inner []any
		if lst, ok := asList(m["list"]); ok && len(lst) > 0 {
			inner = lst
		} else if lst, ok := asList(m["items"]); ok && len(lst) > 0 {
			inner = lst
		} else if lst, ok := asList(m["subjects"]); ok && len(lst) > 0 {
			inner = lst
		} else if lst, ok := asList(m["movieList"]); ok && len(lst) > 0 {
			inner = lst
		} else if custom, ok := asMap(m["customData"]); ok {
			if lst, ok := asList(custom["items"]); ok && len(lst) > 0 {
				inner = lst
			}
		} else if banner, ok := asMap(m["banner"]); ok {
			if lst, ok := asList(banner["banners"]); ok && len(lst) > 0 {
				inner = lst
			}
		}

		var realMovies []any
		for _, i := range inner {
			im, ok := i.(map[string]any)
			if !ok {
				continue
			}
			if subj, ok := asMap(im["subject"]); ok {
				realMovies = append(realMovies, subj)
			} else if Str(firstTruthy(im, "subjectId", "id")) != "" {
				realMovies = append(realMovies, im)
			}
		}
		if len(realMovies) > 0 {
			mapped := make([]any, 0, len(realMovies))
			for _, movie := range realMovies {
				if mm, ok := movie.(map[string]any); ok {
					mapped = append(mapped, MapItem(mm))
				}
			}
			sectionType := firstTruthy(m, "subjectType", "type")
			if sectionType == nil {
				sectionType = "SUBJECTS_MOVIE"
			}
			sections = append(sections, map[string]any{
				"title": title,
				"type":  sectionType,
				"items": mapped,
			})
		}
	}
	if sections == nil {
		return []any{}
	}
	return sections
}
