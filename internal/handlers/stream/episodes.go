package stream

import (
	"strconv"
	"strings"

	"hiotakuv2/internal/mapper"
	"hiotakuv2/internal/moviebox"
	"hiotakuv2/internal/servercore"
)

// FirstAvailableEpisode returns the first season/episode advertised by the
// upstream episode list. Some series start at a later season (e.g. Bigg Boss
// starts at season 13), so (1,1) is not always a valid default.
func FirstAvailableEpisode(client *moviebox.Client, subjectID string) (int, int, bool) {
	res := client.GetEpisodeList(subjectID)
	data := servercore.DataOf(res)
	seasons := servercore.ListOf(data, "seasons")
	if len(seasons) == 0 {
		seasons = servercore.ListOf(res, "seasons")
	}
	if len(seasons) == 0 {
		seasons = servercore.ListOf(data, "seasonList", "list")
	}
	if len(seasons) == 0 {
		seasons = servercore.ListOf(res, "seasonList", "list")
	}

	episodeKeys := []string{"allEp", "epList", "episodeList", "episodes", "list", "items"}
	for _, raw := range seasons {
		sm, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		season, err := strconv.Atoi(mapper.Str(firstNonNil(sm["se"], sm["seasonNumber"], sm["season"])))
		if err != nil || season <= 0 {
			season = 1
		}
		for _, key := range episodeKeys {
			pool := sm[key]
			if pool == nil {
				continue
			}
			if text, isText := pool.(string); isText {
				for _, part := range strings.Split(text, ",") {
					if ep, err := strconv.Atoi(strings.TrimSpace(part)); err == nil && ep > 0 {
						return season, ep, true
					}
				}
			} else if list, isList := pool.([]any); isList {
				for _, item := range list {
					if im, isMap := item.(map[string]any); isMap {
						if ep, err := strconv.Atoi(mapper.Str(firstNonNil(im["ep"], im["episodeNumber"], im["episode_number"], im["episode"]))); err == nil && ep > 0 {
							return season, ep, true
						}
					} else if ep, err := strconv.Atoi(mapper.Str(item)); err == nil && ep > 0 {
						return season, ep, true
					}
				}
			}
		}
		if n, err := strconv.Atoi(mapper.Str(firstNonNil(sm["maxEp"], sm["max_ep"]))); err == nil && n > 0 {
			return season, 1, true
		}
	}

	if n, err := strconv.Atoi(mapper.Str(firstNonNil(data["maxEp"], data["max_ep"], res["maxEp"], res["max_ep"]))); err == nil && n > 0 {
		return 1, 1, true
	}
	return 0, 0, false
}
