package addon

import (
	"strconv"
	"strings"

	"hiotakuv2/internal/mapper"
)

// Addon ID scheme: titles are "mbox-<subjectId>", episodes are
// "mbox-<subjectId>:<season>:<episode>".

const idPrefix = "mbox-"

func titleID(subjectID string) string {
	return idPrefix + subjectID
}

func episodeID(subjectID string, season, episode int) string {
	return titleID(subjectID) + ":" + strconv.Itoa(season) + ":" + strconv.Itoa(episode)
}

// parseTitleID strips the prefix; ok=false when the prefix is missing.
func parseTitleID(id string) (string, bool) {
	if !strings.HasPrefix(id, idPrefix) {
		return "", false
	}
	rest := strings.TrimPrefix(id, idPrefix)
	if rest == "" || strings.Contains(rest, ":") {
		return "", false
	}
	return rest, true
}

// parseEpisodeID splits "mbox-<subjectId>:<season>:<episode>".
func parseEpisodeID(id string) (subjectID string, season, episode int, ok bool) {
	parts := strings.Split(id, ":")
	if len(parts) != 3 {
		return "", 0, 0, false
	}
	subjectID, ok = parseTitleID(parts[0])
	if !ok {
		return "", 0, 0, false
	}
	season, err1 := strconv.Atoi(parts[1])
	episode, err2 := strconv.Atoi(parts[2])
	if err1 != nil || err2 != nil || season < 0 || episode < 0 {
		return "", 0, 0, false
	}
	return subjectID, season, episode, true
}

func typeForSubjectType(subjectType any) string {
	// Upstream: 2 = series, everything else treated as movie (1).
	s := strings.TrimSuffix(strings.TrimSpace(mapper.Str(subjectType)), ".0")
	if n, err := strconv.Atoi(s); err == nil && n == 2 {
		return "series"
	}
	return "movie"
}
