package moviebox

import (
	"fmt"
	"math/rand"
	"strings"
)

// randIntn uses the locked global source from math/rand, safe for concurrent use.
func randIntn(n int) int {
	return rand.Intn(n)
}

func pickString(options []string) string {
	return options[randIntn(len(options))]
}

func randomHex(length int) string {
	const digits = "0123456789abcdef"
	var sb strings.Builder
	for i := 0; i < length; i++ {
		sb.WriteByte(digits[randIntn(len(digits))])
	}
	return sb.String()
}

// RandomSpoofedIP returns a randomised IPv4 address for X-Forwarded-For.
func RandomSpoofedIP() string {
	prefixes := []string{"103.241", "49.36", "117.195", "106.198", "122.162", "157.32", "182.70", "103.58", "27.60", "59.90"}
	return fmt.Sprintf("%s.%d.%d", pickString(prefixes), randIntn(253)+1, randIntn(253)+1)
}

type androidVersion struct{ osVer, buildID string }

// DefaultClientInfo returns randomised device metadata matching the
// Redmi/Android profile used by the official app.
func DefaultClientInfo() map[string]any {
	androidVersions := []androidVersion{
		{"9", "PQ3A.190605.03081104"},
		{"10", "QP1A.191005.007.A3"},
		{"11", "RP1A.200720.011"},
		{"12", "S1B.220414.015"},
		{"13", "TQ2A.230405.003"},
	}
	type device struct{ model, brand string }
	devices := []device{
		{"23078RKD5C", "Redmi"},
		{"2201117TY", "Redmi"},
		{"2201117TG", "Redmi"},
		{"22101316G", "Redmi"},
		{"M2012K11AG", "Redmi"},
		{"M2007J20CG", "Redmi"},
	}
	versionCodes := []any{50020117, 50020118, 50020119, 50020120, 50020121}
	networkTypes := []string{"NETWORK_WIFI", "NETWORK_MOBILE"}
	timezones := []string{"Asia/Kolkata", "Asia/Shanghai", "Asia/Tokyo", "America/New_York", "Europe/London"}

	av := androidVersions[randIntn(len(androidVersions))]
	dev := devices[randIntn(len(devices))]
	gaid := randomHex(8) + "-" + randomHex(4) + "-" + randomHex(4) + "-" + randomHex(4) + "-" + randomHex(12)

	return map[string]any{
		"package_name":    "com.community.oneroom",
		"version_name":    "4.0.01.0813.03",
		"version_code":    versionCodes[randIntn(len(versionCodes))],
		"os":              "android",
		"os_version":      av.osVer,
		"install_ch":      "ps",
		"device_id":       randomHex(32),
		"install_store":   "ps",
		"gaid":            gaid,
		"brand":           dev.brand,
		"model":           dev.model,
		"system_language": "en",
		"net":             pickString(networkTypes),
		"region":          "US",
		"timezone":        pickString(timezones),
		"sp_code":         "40401",
		"X-Play-Mode":     "2",
		"_build_id":       av.buildID,
	}
}

// CleanClientInfo drops private ("_" prefixed) keys from client info.
func CleanClientInfo(info map[string]any) map[string]any {
	clean := make(map[string]any, len(info))
	for k, v := range info {
		if !strings.HasPrefix(k, "_") {
			clean[k] = v
		}
	}
	return clean
}

// UserAgentFromClientInfo builds the Cronet User-Agent string.
func UserAgentFromClientInfo(info map[string]any) string {
	versionCode := infoValue(info, "version_code", "50020121")
	osVer := infoValue(info, "os_version", "13")
	model := infoValue(info, "model", "23078RKD5C")
	buildID := infoValue(info, "_build_id", "TQ2A.230405.003")
	return fmt.Sprintf("com.community.oneroom/%s (Linux; U; Android %s; en_US; %s; Build/%s; Cronet/135.0.7012.3)",
		versionCode, osVer, model, buildID)
}

func infoValue(info map[string]any, key, def string) string {
	v, ok := info[key]
	if !ok || v == nil {
		return def
	}
	return fmt.Sprintf("%v", v)
}
