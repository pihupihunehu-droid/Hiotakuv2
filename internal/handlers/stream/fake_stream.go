package stream

import "strings"

// isFakeStreamURL detects the anti-piracy placeholder/notice clips the
// upstream sometimes serves instead of the real media.
func isFakeStreamURL(u string) bool {
	lower := strings.ToLower(u)
	if lower == "" {
		return false
	}
	return strings.Contains(lower, "notice.mp4") ||
		(strings.Contains(lower, "macdn.aoneroom.com") && strings.Contains(lower, "/other/")) ||
		strings.Contains(lower, "1c7de0bd3393702d9191801f15f88f8d") ||
		strings.Contains(lower, "9a0461bc39da389663bf3dbb17091d3f") ||
		strings.Contains(lower, "80da52722ee7de7a4303290af6783424") ||
		strings.Contains(lower, "b164fbfb4347792950bdfbfb563d39d9")
}

func isHEVCURL(u string) bool {
	lower := strings.ToLower(u)
	return strings.Contains(lower, "h265") || strings.Contains(lower, "x265") ||
		strings.Contains(lower, "hev1") || strings.Contains(lower, "h.265")
}
