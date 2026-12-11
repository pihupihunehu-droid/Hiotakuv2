package moviebox

// Content upstream calls: home, search, detail, categories, rooms, live.

func (c *Client) GetHome(page, pageSize int) map[string]any {
	return c.Request("POST", "/subject-api/daily-movie-rec", nil, map[string]any{
		"page": page, "pageSize": pageSize,
	}, RequestOptions{})
}

// Search tries the v2 search endpoint first, then the legacy one.
func (c *Client) Search(keyword string, page, pageSize, subjectType int) map[string]any {
	payload := map[string]any{
		"keyword":     keyword,
		"page":        page,
		"perPage":     pageSize,
		"pageSize":    pageSize,
		"subjectType": subjectType,
		"type":        subjectType,
		"q":           keyword,
	}
	res := c.Request("POST", "/wefeed-mobile-bff/subject-api/search/v2", nil, payload, RequestOptions{})
	if res != nil && codeEquals(res["code"], 0) {
		return res
	}
	return c.Request("POST", "/wefeed-mobile-bff/subject-api/search", nil, payload, RequestOptions{})
}

func (c *Client) GetMovieDetail(subjectID string) map[string]any {
	return c.Request("GET", "/subject-api/get", map[string]any{"subjectId": subjectID}, nil, RequestOptions{})
}

func (c *Client) GetEpisodeList(seriesID string) map[string]any {
	return c.Request("GET", "/subject-api/season-info", map[string]any{"subjectId": seriesID}, nil, RequestOptions{})
}

func (c *Client) GetRecommendations(subjectID string) map[string]any {
	return c.Request("GET", "/subject-api/related", map[string]any{"subjectId": subjectID}, nil, RequestOptions{})
}

// GetCategories fetches one operating tab (used by most catalogue rows).
func (c *Client) GetCategories(categoryID, page int) map[string]any {
	return c.Request("GET", "/wefeed-mobile-bff/tab-operating", map[string]any{
		"tabId": categoryID, "page": page, "pageSize": 24,
	}, nil, RequestOptions{})
}

// GetHomeList fetches a genre top list by category id (1=trending, 2=movie, ...).
func (c *Client) GetHomeList(categoryID, page int) map[string]any {
	categoryMap := map[int]string{1: "trending", 2: "movie", 3: "tv", 4: "ugc", 5: "sports"}
	categoryType := categoryMap[categoryID]
	if categoryType == "" {
		categoryType = "trending"
	}
	return c.Request("POST", "/wefeed-mobile-bff/subject-api/genre-top", nil, map[string]any{
		"type": categoryType, "page": page, "perPage": 24,
	}, RequestOptions{})
}

func (c *Client) GetRankings(pathVariant string, tabID int) map[string]any {
	return c.Request("GET", pathVariant, map[string]any{
		"tabId": tabID, "categoryType": "all", "page": 1, "perPage": 20,
	}, nil, RequestOptions{})
}

func (c *Client) GetSearchSuggestions() map[string]any {
	return c.Request("GET", "/wefeed-mobile-bff/subject-api/search-rank", map[string]any{
		"page": 1, "pageSize": 10,
	}, nil, RequestOptions{})
}

func (c *Client) GetPlaylistContent(playlistID string, page int) map[string]any {
	return c.Request("GET", "/wefeed-mobile-bff/playlist/content", map[string]any{
		"playlistId": playlistID, "page": page, "pageSize": 20,
	}, nil, RequestOptions{})
}

func (c *Client) GetRelatedPlayback(subjectID string) map[string]any {
	return c.Request("POST", "/wefeed-mobile-bff/subject-api/play-related-rec", nil, map[string]any{
		"subjectId": subjectID,
	}, RequestOptions{})
}

func (c *Client) GetDiscovery() map[string]any {
	return c.Request("POST", "/wefeed-mobile-bff/subject-api/daily-movie-rec", nil, map[string]any{
		"page": 1, "pageSize": 24,
	}, RequestOptions{})
}

func (c *Client) GetTrending() map[string]any {
	return c.GetHome(1, 24)
}

func (c *Client) GetSubjectList(page int, categoryType string) map[string]any {
	return c.Request("POST", "/wefeed-mobile-bff/subject-api/list", nil, map[string]any{
		"page": page, "pageSize": 20, "type": categoryType,
	}, RequestOptions{})
}

func (c *Client) FilterItems(filters map[string]any, page int) map[string]any {
	params := map[string]any{"page": page, "pageSize": 24}
	for k, v := range filters {
		params[k] = v
	}
	return c.Request("GET", "/wefeed-mobile-bff/subject-api/filter-items", params, nil, RequestOptions{})
}

func (c *Client) GetRooms(page int) map[string]any {
	return c.Request("GET", "/wefeed-mobile-bff/room-api/recommend", map[string]any{
		"page": page, "pageSize": 20,
	}, nil, RequestOptions{})
}

func (c *Client) GetRoomDetail(roomID string) map[string]any {
	return c.Request("POST", "/wefeed-mobile-bff/room-api/get", nil, map[string]any{
		"groupId": roomID,
	}, RequestOptions{})
}

func (c *Client) GetRoomPosts(roomID string, page int) map[string]any {
	return c.Request("GET", "/wefeed-mobile-bff/post/list/subject", map[string]any{
		"subjectId": roomID, "page": page, "pageSize": 20,
	}, nil, RequestOptions{})
}

func (c *Client) GetLiveChannels(page int) map[string]any {
	return c.Request("GET", "/wefeed-mobile-bff/subject-api/live/list", map[string]any{
		"page": page, "pageSize": 20,
	}, nil, RequestOptions{})
}

func (c *Client) GetSportsDiscovery() map[string]any {
	return c.Request("GET", "/wefeed-mobile-bff/tab-operating", map[string]any{
		"tabId": "live_sports", "page": 1,
	}, nil, RequestOptions{})
}
