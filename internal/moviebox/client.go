package moviebox

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// HostPool is the upstream gateway host pool, tried in order with failover.
var HostPool = []string{
	"https://apig.inmoviebox.com",
	"https://api6.aoneroom.com",
	"https://api5.aoneroom.com",
	"https://api4.aoneroom.com",
	"https://api4sg.aoneroom.com",
	"https://api3.aoneroom.com",
	"https://api6sg.aoneroom.com",
	"https://api.inmoviebox.com",
}

var retryStatusCodes = map[int]bool{403: true, 406: true, 407: true, 429: true, 500: true, 502: true, 503: true, 504: true}

// RequestOptions carries optional per-request overrides.
type RequestOptions struct {
	Headers      map[string]string
	Timeout      time.Duration
	RetriedAuth  bool
	BaseOverride string
}

// Client is a signed HTTP client for the MovieBox/AOneRoom gateway.
// One Client belongs to one session (its own cookie jar and auth state).
type Client struct {
	Auth *AuthState

	httpClient *http.Client
	spoofedIP  string

	mu            sync.Mutex
	activeHostIdx int
	baseURL       string
}

// NewClient builds a client bound to the given auth state.
func NewClient(auth *AuthState) *Client {
	jar, _ := cookiejar.New(nil)
	return &Client{
		Auth:       auth,
		httpClient: &http.Client{Jar: jar},
		spoofedIP:  RandomSpoofedIP(),
		baseURL:    HostPool[0],
	}
}

// BaseURL returns the host that last answered successfully.
func (c *Client) BaseURLValue() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.baseURL
}

// CookieValue reads a cookie (e.g. signCookie) from the session jar.
func (c *Client) CookieValue(name string) string {
	u, err := url.Parse(c.BaseURLValue())
	if err != nil {
		return ""
	}
	for _, cookie := range c.httpClient.Jar.Cookies(u) {
		if cookie.Name == name {
			return cookie.Value
		}
	}
	return ""
}

// StringifyParam renders a parameter value the way the signature needs it.
func StringifyParam(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case bool:
		if t {
			return "true"
		}
		return "false"
	case int:
		return strconv.Itoa(t)
	case int64:
		return strconv.FormatInt(t, 10)
	case json.Number:
		return t.String()
	case float64:
		if t == float64(int64(t)) {
			return strconv.FormatInt(int64(t), 10)
		}
		return strconv.FormatFloat(t, 'f', -1, 64)
	default:
		return fmt.Sprintf("%v", t)
	}
}

func parseTimestampMs(s string) int64 {
	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		return n
	}
	return time.Now().UnixMilli()
}

// AuthHeaders builds the base gateway headers for one request.
func (c *Client) AuthHeaders(timestamp string, baseURL string) map[string]string {
	tsInt := parseTimestampMs(timestamp)
	buildTag := GenerateXClientBuild(tsInt)
	rawInfo := c.Auth.ClientInfo()
	if len(rawInfo) == 0 {
		rawInfo = DefaultClientInfo()
	}
	clientInfo := CleanClientInfo(rawInfo)
	clientInfo["X-Client-Build"] = buildTag

	versionName := "4.0.01.0813.03"
	if v, ok := clientInfo["version_name"]; ok {
		versionName = fmt.Sprintf("%v", v)
	}
	if baseURL == "" {
		baseURL = HostPool[0]
	}
	infoJSON, _ := json.Marshal(clientInfo)

	return map[string]string{
		"User-Agent":      UserAgentFromClientInfo(rawInfo),
		"Accept":          "application/json",
		"X-M-Version":     versionName,
		"Referer":         baseURL + "/",
		"X-Sign-Version":  "2.0",
		"X-Client-Token":  GenerateClientToken(),
		"X-Client-Build":  buildTag,
		"X-Client-Info":   string(infoJSON),
		"X-Client-Status": "0",
		"X-Play-Mode":     "2",
		"X-Forwarded-For": c.spoofedIP,
		"appid":           "4U01pxRu278GqCZKY9",
		"region":          "IN",
		"lang":            "en",
		"os":              "android",
		"X-Timestamp":     timestamp,
	}
}

type sendResult struct {
	status int
	header http.Header
	body   []byte
}

func (c *Client) sendToHost(baseURL, method, endpoint string, params map[string]any, bodyStr string, timeout time.Duration, extraHeaders map[string]string) (*sendResult, error) {
	parsedBase, _ := url.Parse(baseURL)
	reqParams := make(map[string]any, len(params)+1)
	for k, v := range params {
		reqParams[k] = v
	}
	if _, ok := reqParams["host"]; !ok {
		reqParams["host"] = parsedBase.Host
	}

	endpoints := []string{endpoint}
	if strings.Contains(endpoint, "/wefeed-mobile-bff") {
		endpoints = append(endpoints, strings.Replace(endpoint, "/wefeed-mobile-bff", "", 1))
	} else {
		endpoints = append(endpoints, "/wefeed-mobile-bff"+endpoint)
	}

	timestampMs := time.Now().UnixMilli()
	timestamp := strconv.FormatInt(timestampMs, 10)

	sortedKeys := make([]string, 0, len(reqParams))
	for k := range reqParams {
		sortedKeys = append(sortedKeys, k)
	}
	sort.Strings(sortedKeys)
	parts := make([]string, len(sortedKeys))
	for i, k := range sortedKeys {
		parts[i] = k + "=" + StringifyParam(reqParams[k])
	}
	queryStr := strings.Join(parts, "&")

	var lastErr error
	for attempt, ep := range endpoints {
		fullURL := baseURL + ep
		headers := c.AuthHeaders(timestamp, baseURL)
		buildClientInfo := headers["X-Client-Info"]
		for k, v := range c.Auth.AuthHeaders() {
			headers[k] = v
		}
		if buildClientInfo != "" {
			headers["X-Client-Info"] = buildClientInfo
		}
		for k, v := range extraHeaders {
			headers[k] = v
		}
		headers["Content-Type"] = "application/json;charset=UTF-8"
		headers["x-tr-signature"] = GenerateTrSignature(method, fullURL+"?"+queryStr, bodyStr, timestampMs)

		var bodyReader io.Reader
		upper := strings.ToUpper(method)
		if bodyStr != "" && (upper == "POST" || upper == "PUT") {
			bodyReader = strings.NewReader(bodyStr)
		}
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		req, err := http.NewRequestWithContext(ctx, upper, fullURL, bodyReader)
		cancelTimeout := cancel
		if err != nil {
			cancelTimeout()
			return nil, err
		}
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		req.Host = parsedBase.Host
		values := url.Values{}
		for k, v := range reqParams {
			values.Set(k, StringifyParam(v))
		}
		req.URL.RawQuery = values.Encode()

		resp, err := c.httpClient.Do(req)
		if err != nil {
			cancelTimeout()
			lastErr = err
			continue
		}
		body, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		cancelTimeout()
		if readErr != nil {
			lastErr = readErr
			continue
		}
		result := &sendResult{status: resp.StatusCode, header: resp.Header, body: body}

		// Smart path healing: some edge nodes want the prefix toggled.
		is404 := resp.StatusCode == http.StatusNotFound || strings.Contains(string(body), "404 page not found")
		if is404 && attempt == 0 && len(endpoints) > 1 {
			log.Printf("Retrying with healed path: %s", endpoints[1])
			continue
		}
		return result, nil
	}
	return nil, lastErr
}

func (c *Client) updateSessionFromHeader(header http.Header) {
	raw := header.Get("x-user")
	if raw == "" {
		// http.Header canonicalises keys; scan case-insensitively.
		for k, vs := range header {
			if strings.EqualFold(k, "x-user") && len(vs) > 0 {
				raw = vs[0]
				break
			}
		}
	}
	if raw == "" {
		return
	}
	var userData map[string]any
	if err := json.Unmarshal([]byte(raw), &userData); err != nil {
		return
	}
	token, _ := userData["token"].(string)
	if token == "" {
		return
	}
	userID := StringifyParam(userData["userId"])
	if s, ok := userData["uid"]; ok && userID == "" {
		userID = StringifyParam(s)
	}
	log.Printf("Dynamically updated session token from x-user header, UID: %s", userID)
	c.Auth.UpdateSession(token, userID, userData)
}

// Request performs a signed gateway request with host failover and returns
// the decoded JSON body as a generic map (numbers preserved via UseNumber).
func (c *Client) Request(method, endpoint string, params map[string]any, data any, opts RequestOptions) map[string]any {
	if params == nil {
		params = map[string]any{}
	}
	bodyStr := ""
	if data != nil {
		raw, err := json.Marshal(data)
		if err == nil {
			bodyStr = string(raw)
		}
	}
	timeout := opts.Timeout
	if timeout == 0 {
		timeout = 15 * time.Second
	}

	hosts := HostPool
	startIdx := 0
	c.mu.Lock()
	startIdx = c.activeHostIdx
	c.mu.Unlock()
	if opts.BaseOverride != "" {
		hosts = []string{opts.BaseOverride}
		startIdx = 0
	}

	var response *sendResult
	var responseBase string
	var lastErr error

	for offset := 0; offset < len(hosts); offset++ {
		idx := (startIdx + offset) % len(hosts)
		baseURL := hosts[idx]
		resp, err := c.sendToHost(baseURL, method, endpoint, params, bodyStr, timeout, opts.Headers)
		if err != nil {
			log.Printf("Host %s request exception for %s: %v", baseURL, endpoint, err)
			lastErr = err
			continue
		}
		c.updateSessionFromHeader(resp.header)

		if retryStatusCodes[resp.status] {
			log.Printf("Host %s returned %d for %s; failing over", baseURL, resp.status, endpoint)
			c.mu.Lock()
			c.activeHostIdx = (idx + 1) % len(HostPool)
			c.mu.Unlock()
			if resp.status == 429 {
				delay := 400 * time.Millisecond
				if ra := resp.header.Get("Retry-After"); ra != "" {
					if secs, err := strconv.Atoi(ra); err == nil {
						delay = time.Duration(secs) * time.Second
						if delay > 3*time.Second {
							delay = 3 * time.Second
						}
					}
				}
				time.Sleep(delay)
			}
			response = resp
			responseBase = baseURL
			continue
		}

		c.mu.Lock()
		if opts.BaseOverride == "" {
			c.activeHostIdx = idx
		}
		c.baseURL = baseURL
		c.mu.Unlock()
		response = resp
		responseBase = baseURL
		break
	}
	_ = responseBase

	if response == nil {
		msg := "All hosts exhausted"
		if lastErr != nil {
			msg = lastErr.Error()
		}
		log.Printf("All hosts exhausted for %s: %v", endpoint, lastErr)
		return map[string]any{"code": 500, "msg": msg}
	}

	// One guest-token refresh retry on 401/403.
	if (response.status == 401 || response.status == 403) && c.Auth.IsGuestMode() &&
		!strings.Contains(endpoint, "visitor-login") && !opts.RetriedAuth {
		log.Printf("Refreshing guest session via visitor-login after %d", response.status)
		if res := c.VisitorLogin(); fmt.Sprintf("%v", res["status"]) == "success" {
			retryOpts := opts
			retryOpts.RetriedAuth = true
			return c.Request(method, endpoint, params, data, retryOpts)
		}
	}

	return decodeUpstreamJSON(response.body)
}

func decodeUpstreamJSON(body []byte) map[string]any {
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	var out map[string]any
	if err := dec.Decode(&out); err == nil && out != nil {
		return out
	}
	text := string(body)
	log.Printf("Failed to decode JSON, status text: %s", truncate(text, 500))
	if strings.EqualFold(strings.TrimSpace(text), "ok") {
		return map[string]any{"code": 0, "msg": "ok", "data": map[string]any{}}
	}
	return map[string]any{"code": 1, "msg": "Server Error: " + truncate(text, 50), "data": map[string]any{}}
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}
