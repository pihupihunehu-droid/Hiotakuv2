package hentaitv

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const (
	BaseURL   = "https://hentai.tv"
	BrowseAPI = "https://hentai.tv/api/browse"
	SearchAPI = "https://hentai.tv/api/search"
)

type Client struct {
	http *http.Client
}

func New() *Client {
	return &Client{http: &http.Client{Timeout: 20 * time.Second}}
}

type Video struct {
	ID           string   `json:"id"`
	Slug         string   `json:"slug"`
	Title        string   `json:"title"`
	TitleSlug    string   `json:"titleSlug"`
	Ep           int      `json:"ep"`
	Cover        string   `json:"cover"`
	Thumb        string   `json:"thumb"`
	EmbedURL     string   `json:"embedUrl"`
	Description  string   `json:"description"`
}

type browseResponse struct {
	Videos []Video `json:"videos"`
}

type searchResponse struct {
	Videos []Video `json:"videos"`
}

func (c *Client) getJSON(u string, out any) error {
	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	req.Header.Set("Accept", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("upstream status %d", resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func (c *Client) Browse(page int) ([]Video, error) {
	if page < 1 {
		page = 1
	}
	var res browseResponse
	if err := c.getJSON(fmt.Sprintf("%s?sort=recent&page=%d", BrowseAPI, page), &res); err != nil {
		return nil, err
	}
	return res.Videos, nil
}

func (c *Client) Search(query string) ([]Video, error) {
	var res searchResponse
	if err := c.getJSON(SearchAPI+"?q="+url.QueryEscape(query), &res); err != nil {
		return nil, err
	}
	return res.Videos, nil
}

func (c *Client) EpisodesForTitle(titleSlug string) ([]Video, error) {
	query := strings.ReplaceAll(titleSlug, "-", " ")
	videos, err := c.Search(query)
	if err != nil {
		return nil, err
	}
	out := make([]Video, 0, len(videos))
	seen := map[string]bool{}
	for _, v := range videos {
		if v.TitleSlug != titleSlug || seen[v.Slug] {
			continue
		}
		seen[v.Slug] = true
		out = append(out, v)
	}
	if len(out) == 0 {
		parts := strings.Fields(query)
		if len(parts) > 2 {
			videos2, err2 := c.Search(strings.Join(parts[:2], " "))
			if err2 == nil {
				for _, v := range videos2 {
					if v.TitleSlug != titleSlug || seen[v.Slug] {
						continue
					}
					seen[v.Slug] = true
					out = append(out, v)
				}
			}
		}
	}
	for i := 0; i < len(out); i++ {
		for j := i + 1; j < len(out); j++ {
			if out[j].Ep < out[i].Ep {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out, nil
}

func (c *Client) FindBySlug(slug string) (Video, bool) {
	query := strings.ReplaceAll(slug, "-", " ")
	videos, err := c.Search(query)
	if err == nil {
		for _, v := range videos {
			if v.Slug == slug {
				return v, true
			}
		}
	}
	for page := 1; page <= 2; page++ {
		list, err := c.Browse(page)
		if err != nil {
			break
		}
		for _, v := range list {
			if v.Slug == slug {
				return v, true
			}
		}
	}
	return Video{}, false
}

type StreamInfo struct {
	MP4      string
	Subtitle string
}

var dataIDRe = regexp.MustCompile(`data-id="(/player\.php\?[^"]+)"`)

func (c *Client) ResolveStream(embedURL string) (StreamInfo, error) {
	req, err := http.NewRequest("GET", embedURL, nil)
	if err != nil {
		return StreamInfo{}, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	req.Header.Set("Referer", BaseURL+"/")
	resp, err := c.http.Do(req)
	if err != nil {
		return StreamInfo{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return StreamInfo{}, fmt.Errorf("embed status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return StreamInfo{}, err
	}
	m := dataIDRe.FindSubmatch(body)
	if len(m) < 2 {
		return StreamInfo{}, fmt.Errorf("no data-id found")
	}
	parsed, err := url.Parse(string(m[1]))
	if err != nil {
		return StreamInfo{}, fmt.Errorf("bad player url")
	}
	q := parsed.Query()
	vid := decodeB64(q.Get("vid"))
	sub := decodeB64(q.Get("s"))
	mp4 := vid
	if strings.Contains(vid, "|") {
		mp4 = strings.SplitN(vid, "|", 2)[0]
	}
	if mp4 == "" || !strings.HasPrefix(mp4, "http") {
		return StreamInfo{}, fmt.Errorf("no mp4 url")
	}
	return StreamInfo{MP4: mp4, Subtitle: sub}, nil
}

func decodeB64(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	for _, dec := range []func(string) ([]byte, error){
		base64.RawURLEncoding.DecodeString,
		base64.URLEncoding.DecodeString,
		base64.RawStdEncoding.DecodeString,
		base64.StdEncoding.DecodeString,
	} {
		if b, err := dec(s); err == nil {
			return string(b)
		}
	}
	pad := (-len(s)) % 4
	if pad > 0 {
		s2 := s + strings.Repeat("=", pad)
		for _, dec := range []func(string) ([]byte, error){base64.URLEncoding.DecodeString, base64.StdEncoding.DecodeString} {
			if b, err := dec(s2); err == nil {
				return string(b)
			}
		}
	}
	return ""
}

func ImageURL(path string) string {
	if path == "" {
		return ""
	}
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		return path
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return BaseURL + path
}
