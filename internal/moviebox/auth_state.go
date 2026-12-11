package moviebox

import (
	"encoding/json"
	"sync"
)

// DefaultGuestToken is the bundled anonymous guest JWT used before the
// server bootstraps a fresh visitor-login token.
const DefaultGuestToken = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1aWQiOjcwNjU5NDg0MTAyMTM4MTYyMzIsInV0cCI6MSwiZXhwIjoxNzkxNzMyMjMzLCJpYXQiOjE3ODM5NTU5MzN9.7iyEzTj4vWAbOF0oXwNnZ0p3Nc1QaO6K9eMiGFyVfGs"

const defaultGuestUserID = "7065948410213816232"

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
	return &AuthState{
		token:      DefaultGuestToken,
		userID:     defaultGuestUserID,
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
	a.token = DefaultGuestToken
	a.userID = defaultGuestUserID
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
