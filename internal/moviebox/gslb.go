package moviebox

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ConvertDomains uses the GSLB service to resolve working mirror domains.
func (c *Client) ConvertDomains(domains []string) map[string]any {
	if len(domains) == 0 {
		base := c.BaseURLValue()
		if parsed, err := url.Parse(base); err == nil {
			domains = []string{parsed.Host}
		}
	}
	packageName := "com.community.oneroom"
	deviceID := "868203051234567"
	payload := map[string]any{
		"appId":    packageName,
		"key":      SHA256Hex(deviceID),
		"oldKey":   "",
		"domains":  domains,
		"mcc":      "404",
		"locale":   "IN",
		"language": "en",
		"model":    "SM-S918B",
	}
	body, _ := json.Marshal(payload)

	req, err := http.NewRequest("POST", "https://gslb.shalltry.com/gslb/domain/convert", bytes.NewReader(body))
	if err != nil {
		return map[string]any{}
	}
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Gslb-Sign", GenerateGSLBSign(packageName, deviceID))
	req.Header.Set("User-Agent", "okhttp/4.11.0")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("GSLB conversion failed: %v", err)
		return map[string]any{}
	}
	defer resp.Body.Close()

	var data map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		log.Printf("GSLB decode failed: %v", err)
		return map[string]any{}
	}
	if codeEquals(data["code"], 0) {
		if conv, ok := data["data"].(map[string]any); ok {
			return conv
		}
	}
	_ = strings.TrimSpace
	return map[string]any{}
}
