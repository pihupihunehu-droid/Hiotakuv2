package session

import (
	"crypto/rand"
	"fmt"
	"log"
	"sync"

	"hiotakuv2/internal/moviebox"
)

// Session bundles one auth state with its signed client.
type Session struct {
	ID     string
	Auth   *moviebox.AuthState
	Client *moviebox.Client
}

// Store keeps live sessions by id. Sessions are in-memory only.
type Store struct {
	mu       sync.RWMutex
	sessions map[string]*Session
}

// NewStore creates an empty store.
func NewStore() *Store {
	return &Store{sessions: map[string]*Session{}}
}

func newUUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%d", 1)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// Create makes a new session and bootstraps fresh guest credentials via
// the official visitor-login endpoint.
func (st *Store) Create() *Session {
	sid := newUUID()
	auth := moviebox.NewAuthState()
	client := moviebox.NewClient(auth)
	sess := &Session{ID: sid, Auth: auth, Client: client}

	st.mu.Lock()
	st.sessions[sid] = sess
	st.mu.Unlock()

	log.Printf("Created new session: %s", sid)
	res := client.VisitorLogin()
	if fmt.Sprintf("%v", res["status"]) == "success" {
		token := auth.Token()
		if len(token) > 30 {
			token = token[:30]
		}
		log.Printf("Bootstrap guest token success: %s... UID: %s", token, auth.UserID())
	} else {
		log.Printf("visitor-login returned error: %v", res)
	}
	return sess
}

// Get looks up a session by id.
func (st *Store) Get(id string) (*Session, bool) {
	if id == "" {
		return nil, false
	}
	st.mu.RLock()
	defer st.mu.RUnlock()
	sess, ok := st.sessions[id]
	return sess, ok
}

// GetOrCreate returns the existing session for id, or creates a new one.
// The second return value is true when a new session was created.
func (st *Store) GetOrCreate(id string) (*Session, bool) {
	if sess, ok := st.Get(id); ok {
		return sess, false
	}
	return st.Create(), true
}

// Delete removes a session.
func (st *Store) Delete(id string) {
	st.mu.Lock()
	defer st.mu.Unlock()
	delete(st.sessions, id)
}
