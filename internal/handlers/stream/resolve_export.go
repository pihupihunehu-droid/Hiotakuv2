package stream

import "hiotakuv2/internal/moviebox"

// Resolved is the exported subset of a stream resolution, used by the
// Hiotaku addon handlers to build playable stream entries.
type Resolved struct {
	URL       string
	Cookie    string
	Referer   string
	Duration  int
	Subtitles []any
}

// ResolveStream resolves the best playable stream for a title/episode.
// ok is false when no usable stream could be found.
func ResolveStream(client *moviebox.Client, subjectID string, season, episode int, quality, resourceID string) (Resolved, bool) {
	result := resolveStream(client, subjectID, season, episode, quality, resourceID)
	if result.ErrMsg != "" || result.Payload == nil {
		return Resolved{}, false
	}
	url, _ := result.Payload["url"].(string)
	if url == "" {
		return Resolved{}, false
	}
	cookie, _ := result.Payload["cookie"].(string)
	referer, _ := result.Payload["referer"].(string)
	duration, _ := result.Payload["duration"].(int)
	subs, _ := result.Payload["subtitles"].([]any)
	return Resolved{URL: url, Cookie: cookie, Referer: referer, Duration: duration, Subtitles: subs}, true
}
