package hentaitv

import "strings"

const (
	prefix       = "htv-"
	seriesPrefix = "htv-s-"
	epPrefix     = "htv-e-"
)

func seriesID(titleSlug string) string { return seriesPrefix + titleSlug }
func episodeID(slug string) string     { return epPrefix + slug }

func parseSeriesID(id string) (string, bool) {
	if !strings.HasPrefix(id, seriesPrefix) {
		return "", false
	}
	v := strings.TrimPrefix(id, seriesPrefix)
	if v == "" || strings.Contains(v, ":") {
		return "", false
	}
	return v, true
}

func parseEpisodeID(id string) (string, bool) {
	if !strings.HasPrefix(id, epPrefix) {
		return "", false
	}
	v := strings.TrimPrefix(id, epPrefix)
	if v == "" || strings.Contains(v, ":") {
		return "", false
	}
	return v, true
}
