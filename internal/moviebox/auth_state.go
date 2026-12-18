package moviebox

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"strings"
	"sync"
)

// DefaultGuestToken is the bundled anonymous guest JWT used before the
// server bootstraps a fresh visitor-login token. If visitor-login is blocked
// by an upstream edge (e.g. a datacenter IP), this keeps the API usable.
const DefaultGuestToken = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1aWQiOjc3Njk0NTM2NzIzNjI1Njk5MjAsImV4cCI6MTgwNTM2NDg1OCwiaWF0IjoxNzk3NTg4NTU4fQ.JvVuEgSPeMxI70Fm7ck7wY7ttPY7P5nUsCxLXWzLRJ4"

const defaultGuestUserID = "7769453672362569920"

// guestCredentials returns the bundled guest token, allowing a long-lived
// token to be injected with MOVIEBOX_GUEST_TOKEN before the next refresh.
func guestCredentials() (string, string) {
	token := os.Getenv("MOVIEBOX_GUEST_TOKEN")
	if token == "" {
		return DefaultGuestToken, defaultGuestUserID
	}
	userID := ""
	if parts := strings.Split(token, "."); len(parts) >= 2 {
		if raw, err := base64.RawURLEncoding.DecodeString(parts[1]); err == nil {
			var claims map[string]any
			if json.Unmarshal(raw, &claims) == nil {
				userID = StringifyParam(claims["uid"])
			}
		}
	}
	if userID == "" {
		userID = defaultGuestUserID
	}
	return token, userID
}

// AuthState holds the credentials and device profile for one session.
// It is safe for concurrent use.
type AuthState struct {
	mu         sync.RWMutex
	token      string
	userID     string
	loggedIn   bool
	guestMode  bool
	clientInfo map[string]any
	userInfo   any
}

// NewAuthState creates a guest-mode auth state.
func NewAuthState() *AuthState {
	token, userID := guestCredentials()
	return &AuthState{
		token:      token,
		userID:     userID,
		loggedIn:   true,
		guestMode:  true,
		clientInfo: DefaultClientInfo(),
	}
}

// Token returns the current bearer token.
func (a *AuthState) Token() string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.token
}

// UserID returns the current user id.
func (a *AuthState) UserID() string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.userID
}

// IsGuestMode reports whether this state is an anonymous guest session.
func (a *AuthState) IsGuestMode() bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.guestMode
}

// IsLoggedIn reports whether a token is present.
func (a *AuthState) IsLoggedIn() bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.loggedIn
}

// UserInfo returns the last known user profile payload, if any.
func (a *AuthState) UserInfo() any {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.userInfo
}

// ClientInfo returns a copy of the raw client info (including private keys).
func (a *AuthState) ClientInfo() map[string]any {
	a.mu.RLock()
	defer a.mu.RUnlock()
	out := make(map[string]any, len(a.clientInfo))
	for k, v := range a.clientInfo {
		out[k] = v
	}
	return out
}

// LoginGuest resets the state back to the bundled anonymous guest.
func (a *AuthState) LoginGuest() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.token, a.userID = guestCredentials()
	a.loggedIn = true
	a.guestMode = true
	a.userInfo = nil
}

// UpdateSession stores a fresh token / user id / profile.
func (a *AuthState) UpdateSession(token, userID string, userInfo any) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if token != "" {
		a.token = token
	}
	if userID != "" {
		a.userID = userID
	}
	if userInfo != nil {
		a.userInfo = userInfo
	}
	a.loggedIn = true
}

// SetGuestMode flips the guest flag (cleared after a real login/register).
func (a *AuthState) SetGuestMode(guest bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.guestMode = guest
}

// AuthHeaders returns the authentication headers for the current state.
func (a *AuthState) AuthHeaders() map[string]string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	headers := map[string]string{}
	if a.loggedIn && a.token != "" {
		headers["Authorization"] = "Bearer " + a.token
		headers["X-Client-Status"] = "0"
	} else {
		headers["X-Client-Token"] = GenerateClientToken()
		headers["X-Client-Status"] = "1"
	}
	clean := CleanClientInfo(a.clientInfo)
	if raw, err := json.Marshal(clean); err == nil {
		headers["X-Client-Info"] = string(raw)
	}
	return headers
}
