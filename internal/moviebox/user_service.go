package moviebox

import "fmt"

// GetProfile fetches the comprehensive user profile.
func (c *Client) GetProfile() map[string]any {
	return c.Request("GET", "/wefeed-mobile-bff/user-api/profile/v2", nil, nil, RequestOptions{})
}

// GetHistory fetches watch history (seeType 2).
func (c *Client) GetHistory(page, perPage int) map[string]any {
	return c.Request("GET", "/wefeed-mobile-bff/subject-api/see-list-v2", map[string]any{
		"page": fmt.Sprintf("%d", page), "pageSize": fmt.Sprintf("%d", perPage), "seeType": "2",
	}, nil, RequestOptions{})
}

// GetWatchlist fetches the watchlist (seeType 1).
func (c *Client) GetWatchlist(page, perPage int) map[string]any {
	return c.Request("GET", "/wefeed-mobile-bff/subject-api/see-list-v2", map[string]any{
		"page": fmt.Sprintf("%d", page), "pageSize": fmt.Sprintf("%d", perPage), "seeType": "1",
	}, nil, RequestOptions{})
}

// ToggleWatchlist adds (action 1) or removes (action 2) a watchlist entry,
// syncing both the modern BFF and the legacy collect endpoints.
func (c *Client) ToggleWatchlist(subjectID string, action, subjectType int) map[string]any {
	payload := map[string]any{
		"subjectId":   subjectID,
		"SubjectId":   subjectID,
		"Subject":     subjectID,
		"subject":     subjectID,
		"action":      action,
		"subjectType": subjectType,
		"SubjectType": subjectType,
	}
	bffRes := c.Request("POST", "/wefeed-mobile-bff/subject-api/want-to-see", nil, payload, RequestOptions{})

	status := 0
	if action == 1 {
		status = 1
	}
	_ = c.Request("POST", "/wefeed-mobile-bff/subject-api/collect", nil, map[string]any{
		"subjectId":   subjectID,
		"Subject":     subjectID,
		"SubjectId":   subjectID,
		"status":      status,
		"subjectType": subjectType,
	}, RequestOptions{})
	return bffRes
}

// ReportHistory reports playback progress for a subject.
func (c *Client) ReportHistory(subjectID string, progressMs, totalMs, status int) map[string]any {
	payload := map[string]any{
		"list": []any{
			map[string]any{
				"subjectId": subjectID,
				"id":        subjectID,
				"seeTime":   progressMs,
				"totalTime": totalMs,
				"status":    status,
			},
		},
	}
	return c.Request("POST", "/wefeed-mobile-bff/subject-api/have-seen", nil, payload, RequestOptions{})
}
