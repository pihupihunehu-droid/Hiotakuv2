package moviebox

import "time"

var playInfoHeaders = map[string]string{
	"User-Agent":  "MovieBox/4.0.02 (Android 14; Pixel 6)",
	"X-M-Version": "4.0.02",
}

// PlayInfoV2 calls the play-info/v2 endpoint. season/episode are optional;
// pass nil to omit them (required for movies on some regions).
func (c *Client) PlayInfoV2(subjectID string, season, episode *int) map[string]any {
	params := map[string]any{"subjectId": subjectID}
	if season != nil && *season > 0 {
		params["se"] = *season
	}
	if episode != nil && *episode > 0 {
		params["ep"] = *episode
	}
	return c.Request("GET", "/wefeed-mobile-bff/subject-api/play-info/v2", params, nil, RequestOptions{Headers: playInfoHeaders})
}

// ResourcesV2 fetches resource mirrors with isVip=true spoofing.
func (c *Client) ResourcesV2(subjectID string, season, episode, page, perPage int) map[string]any {
	params := map[string]any{
		"subjectId":     subjectID,
		"page":          page,
		"perPage":       perPage,
		"all":           0,
		"startPosition": 1,
		"endPosition":   1,
		"pagerMode":     2,
		"resolution":    0,
		"isVip":         "true",
	}
	if season > 0 || episode > 0 {
		params["se"] = season
		params["epFrom"] = episode
		params["epTo"] = episode
	}
	return c.Request("GET", "/wefeed-mobile-bff/subject-api/resource/v2", params, nil, RequestOptions{Timeout: 15 * time.Second})
}

// RecoverResourcePositionV2 recovers the real media link for trap clips.
func (c *Client) RecoverResourcePositionV2(subjectID, resourceID, failURL string) map[string]any {
	return c.Request("GET", "/wefeed-mobile-bff/subject-api/resource-position/v2", map[string]any{
		"subjectId":   subjectID,
		"resourceId":  resourceID,
		"failUrl":     failURL,
		"failCode":    "404",
		"resourceNum": "0",
		"isVip":       "true",
	}, nil, RequestOptions{})
}

// PlayInfo calls the legacy play-info endpoint.
func (c *Client) PlayInfo(subjectID string, season, episode int, resourceID string) map[string]any {
	params := map[string]any{
		"subjectId": subjectID,
		"se":        season,
		"ep":        episode,
	}
	if resourceID != "" {
		params["resourceId"] = resourceID
	}
	return c.Request("GET", "/wefeed-mobile-bff/subject-api/play-info", params, nil, RequestOptions{Headers: playInfoHeaders})
}
