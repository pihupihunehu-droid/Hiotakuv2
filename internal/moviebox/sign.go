package moviebox

import (
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	gatewaySecretOnline = "76iRl07s0xSN9jqmEWAt79EBJZulIQIsV64FZr2O"
	stockCertSHA256     = "03d4b741632d136bc23e2de4c6adcdb7712f1980b619c183221801730bbd0410"
	buildTagSalt        = "oneroom"
	signatureBodyMax    = 102400
)

// MD5Hex returns the hex MD5 of s. An empty input yields "" (matching the
// Python helper, which the signature scheme relies on for empty bodies).
func MD5Hex(s string) string {
	if s == "" {
		return ""
	}
	sum := md5.Sum([]byte(s))
	return hex.EncodeToString(sum[:])
}

// SHA256Hex returns the hex SHA256 of s (empty input yields "").
func SHA256Hex(s string) string {
	if s == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func reverseString(s string) string {
	b := []byte(s)
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
	return string(b)
}

// GenerateClientToken builds the X-Client-Token value:
//
//	<timestamp_ms>,<md5(reversed_timestamp)>
func GenerateClientToken() string {
	ts := strconv.FormatInt(time.Now().UnixMilli(), 10)
	return ts + "," + MD5Hex(reverseString(ts))
}

// GenerateXClientBuild builds the X-Client-Build stamp:
//
//	<stamp>.<md5(certSHA256 + "oneroom" + stamp)>
func GenerateXClientBuild(timestampMs int64) string {
	stamp := fmt.Sprintf("%d%03d000%d", timestampMs/1000, timestampMs%1000, randIntn(1000))
	tag := MD5Hex(stockCertSHA256 + buildTagSalt + stamp)
	return stamp + "." + tag
}

// GenerateTrSignature signs a request the way the MovieBox gateway expects.
//
// Canonical string:
//
//	METHOD\nAccept\nContent-Type\nContent-Length\ntimestamp\nbodyMD5\npath?sorted_query
//
// Output format: "<timestamp>|2|<base64 hmac-md5>"
func GenerateTrSignature(method, rawURL, body string, timestampMs int64) string {
	parsed, _ := url.Parse(rawURL)
	path := ""
	queryString := ""
	if parsed != nil {
		path = parsed.Path
		values, _ := url.ParseQuery(parsed.RawQuery)
		type kv struct{ k, v string }
		var pairs []kv
		for k, vs := range values {
			for _, v := range vs {
				pairs = append(pairs, kv{k, v})
			}
		}
		sort.SliceStable(pairs, func(i, j int) bool { return pairs[i].k < pairs[j].k })
		parts := make([]string, len(pairs))
		for i, p := range pairs {
			parts[i] = p.k + "=" + p.v
		}
		queryString = strings.Join(parts, "&")
	}

	resource := path
	if queryString != "" {
		resource = path + "?" + queryString
	}

	bodyBytes := []byte(body)
	bodyForMD5 := bodyBytes
	if len(bodyForMD5) > signatureBodyMax {
		bodyForMD5 = bodyForMD5[:signatureBodyMax]
	}
	bodyMD5 := ""
	if len(bodyBytes) > 0 {
		bodyMD5 = MD5Hex(string(bodyForMD5))
	}
	contentLength := ""
	if len(bodyBytes) > 0 {
		contentLength = strconv.Itoa(len(bodyBytes))
	}

	canonical := strings.Join([]string{
		strings.ToUpper(method),
		"application/json",
		"application/json;charset=UTF-8",
		contentLength,
		strconv.FormatInt(timestampMs, 10),
		bodyMD5,
		resource,
	}, "\n")

	key, err := base64.StdEncoding.DecodeString(gatewaySecretOnline)
	if err != nil {
		key = []byte(gatewaySecretOnline)
	}
	mac := hmac.New(md5.New, key)
	_, _ = mac.Write([]byte(canonical))
	sig := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	return fmt.Sprintf("%d|2|%s", timestampMs, sig)
}

// GenerateGSLBSign computes the X-Gslb-Sign header value:
//
//	sha256(packageName + sha256(deviceId))
func GenerateGSLBSign(packageName, deviceID string) string {
	return SHA256Hex(packageName + SHA256Hex(deviceID))
}
