package root

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"hiotakuv2/internal/httputil"
	"hiotakuv2/internal/servercore"
)

// debugUpstreamHandler reports guest-token and upstream health without
// exposing the token itself. Useful when a hosting edge blocks visitor login.
func debugUpstreamHandler(srv *servercore.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess := srv.Session(w, r)
		login := sess.Client.VisitorLogin()
		loginRes, _ := login["res"].(map[string]any)
		home := sess.Client.GetHome(1, 24)
		data := servercore.DataOf(home)
		items := servercore.ListOf(data, "list", "items", "subjects")

		token := sess.Auth.Token()
		claims := jwtClaims(token)
		expired := false
		if exp, ok := claims["exp"].(float64); ok {
			expired = int64(exp) < time.Now().Unix()
		}

		httputil.WriteJSON(w, http.StatusOK, map[string]any{
			"host": sess.Client.BaseURLValue(),
			"auth": map[string]any{
				"uid":          sess.Auth.UserID(),
				"guest":        sess.Auth.IsGuestMode(),
				"token_prefix": tokenPrefix(token),
				"exp":          claims["exp"],
				"expired":      expired,
			},
			"visitor": map[string]any{
				"status":  login["status"],
				"message": login["message"],
				"code":    loginRes["code"],
				"msg":     loginRes["msg"],
			},
			"home": map[string]any{
				"code":      home["code"],
				"msg":       home["msg"],
				"items":     len(items),
				"data_keys": mapKeys(data),
			},
		})
	}
}

func tokenPrefix(token string) string {
	if len(token) > 24 {
		return token[:24] + "..."
	}
	return token
}

func jwtClaims(token string) map[string]any {
	parts := strings.Split(token, ".")
	if len(parts) < 2 {
		return map[string]any{}
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return map[string]any{}
	}
	var claims map[string]any
	if json.Unmarshal(raw, &claims) != nil {
		return map[string]any{}
	}
	return claims
}

func mapKeys(v any) []string {
	m, ok := v.(map[string]any)
	if !ok {
		return []string{}
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
