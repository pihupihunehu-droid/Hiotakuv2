package detail

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"hiotakuv2/internal/httputil"
	"hiotakuv2/internal/mapper"
	"hiotakuv2/internal/servercore"
)

// GET /episodes/{series_id} — season/episode listing for a series.
func episodesHandler(srv *servercore.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		seriesID := r.PathValue("id")
		sess := srv.Session(w, r)
		res := sess.Client.GetEpisodeList(seriesID)
		data := servercore.DataOf(res)

		rawSeasons := servercore.ListOf(data, "seasons")
		if len(rawSeasons) == 0 {
			rawSeasons = servercore.ListOf(res, "seasons")
		}
		if len(rawSeasons) == 0 {
			rawSeasons = servercore.ListOf(data, "seasonList", "list")
		}

		mappedSeasons := []any{}
		seasonKeys := []string{"allEp", "epList", "episodeList", "episodes", "list", "items"}
		for _, rawSeason := range rawSeasons {
			sm, ok := rawSeason.(map[string]any)
			if !ok {
				continue
			}
			num := sm["se"]
			if num == nil || mapper.Str(num) == "" {
				num = sm["seasonNumber"]
			}
			if num == nil || mapper.Str(num) == "" {
				num = 1
			}
			numStr := mapper.Str(num)

			eps := []any{}
			for _, key := range seasonKeys {
				pool, exists := sm[key]
				if !exists || pool == nil {
					continue
				}
				if poolStr, isStr := pool.(string); isStr {
					for _, eNum := range strings.Split(poolStr, ",") {
						if eNum != "" {
							eps = append(eps, episodeEntry(seriesID, numStr, eNum, ""))
						}
					}
				} else if list, isList := pool.([]any); isList {
					for _, item := range list {
						if im, isMap := item.(map[string]any); isMap {
							en := mapper.Str(im["ep"])
							if en == "" {
								en = mapper.Str(im["episodeNumber"])
							}
							if en == "" {
								en = mapper.Str(im["episode_number"])
							}
							if en != "" {
								eps = append(eps, episodeEntry(seriesID, numStr, en, mapper.Str(im["title"])))
							}
						} else {
							eps = append(eps, episodeEntry(seriesID, numStr, mapper.Str(item), ""))
						}
					}
				}
				if len(eps) > 0 {
					break
				}
			}

			if len(eps) == 0 {
				maxEp := mapper.Str(sm["maxEp"])
				if maxEp == "" {
					maxEp = mapper.Str(sm["max_ep"])
				}
				if n, err := strconv.Atoi(maxEp); err == nil && n > 0 {
					for i := 1; i <= n; i++ {
						eps = append(eps, episodeEntry(seriesID, numStr, strconv.Itoa(i), ""))
					}
				}
			}

			if len(eps) > 0 {
				mappedSeasons = append(mappedSeasons, map[string]any{"seasonNumber": num, "episodes": eps})
			}
		}

		httputil.WriteJSON(w, http.StatusOK, map[string]any{
			"code": 0, "data": map[string]any{"seasons": mappedSeasons},
		})
	}
}

func episodeEntry(seriesID, seasonNum, episodeNum, title string) map[string]any {
	if title == "" {
		title = fmt.Sprintf("Episode %s", episodeNum)
	}
	return map[string]any{
		"episodeNumber": episodeNum,
		"title":         title,
		"id":            fmt.Sprintf("%s_%s_%s", seriesID, seasonNum, episodeNum),
	}
}
