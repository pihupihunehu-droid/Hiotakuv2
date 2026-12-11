package servercore

import (
	"net/http"

	"hiotakuv2/internal/config"
	"hiotakuv2/internal/session"
)

// Server carries the shared dependencies every handler needs.
type Server struct {
	Sessions *session.Store
	Config   config.Config
}

// NewServer builds a Server from config.
func NewServer(cfg config.Config) *Server {
	return &Server{Sessions: session.NewStore(), Config: cfg}
}

const sessionCookieName = "session_id"
const sessionMaxAge = 3600 * 24 * 30

// Session resolves the caller's session from the session_id cookie,
// creating (and cookie-setting) a fresh one when needed.
func (s *Server) Session(w http.ResponseWriter, r *http.Request) *session.Session {
	var cookieID string
	if cookie, err := r.Cookie(sessionCookieName); err == nil {
		cookieID = cookie.Value
	}
	sess, created := s.Sessions.GetOrCreate(cookieID)
	if created {
		s.SetSessionCookie(w, sess.ID)
	}
	return sess
}

// SetSessionCookie writes the long-lived session cookie.
func (s *Server) SetSessionCookie(w http.ResponseWriter, id string) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    id,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   sessionMaxAge,
	})
}

// ClearSessionCookie deletes the session cookie.
func (s *Server) ClearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}
