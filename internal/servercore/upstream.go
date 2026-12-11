package servercore

// DataOf returns the "data" object of an upstream response (empty if absent).
func DataOf(res map[string]any) map[string]any {
	if res == nil {
		return map[string]any{}
	}
	if data, ok := res["data"].(map[string]any); ok && data != nil {
		return data
	}
	return map[string]any{}
}

// ListOf returns the first list found under any of keys in m (empty if none).
func ListOf(m map[string]any, keys ...string) []any {
	for _, k := range keys {
		if list, ok := m[k].([]any); ok && list != nil {
			return list
		}
	}
	return []any{}
}

// MapList converts a list of upstream maps with fn, skipping non-maps.
func MapList(list []any, fn func(map[string]any) map[string]any) []any {
	out := []any{}
	for _, item := range list {
		if m, ok := item.(map[string]any); ok {
			out = append(out, fn(m))
		}
	}
	return out
}
