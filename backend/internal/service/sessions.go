package service

import (
	"crypto/rand"
	"crypto/sha256"
	"sync"
	"time"

	"cinematheque/internal/model"
)

// SessionLength is how long a sign-in lasts.
const SessionLength = 30 * 24 * time.Hour

type session struct {
	userID  string
	expires time.Time
}

// sessions lives in memory: restarting the server signs everyone out.
// Only a digest of each token is kept.
type sessions struct {
	mu  sync.Mutex
	now model.Clock
	all map[[32]byte]session
}

func newSessions(now model.Clock) *sessions {
	return &sessions{now: now, all: map[[32]byte]session{}}
}

func (s *sessions) start(userID string) string {
	token := rand.Text() + rand.Text()
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, v := range s.all {
		if !s.now().Before(v.expires) {
			delete(s.all, k)
		}
	}
	s.all[sha256.Sum256([]byte(token))] = session{userID, s.now().Add(SessionLength)}
	return token
}

func (s *sessions) user(token string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.all[sha256.Sum256([]byte(token))]
	return v.userID, ok && s.now().Before(v.expires)
}

func (s *sessions) end(token string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.all, sha256.Sum256([]byte(token)))
}

func (s *sessions) endAll(userID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, v := range s.all {
		if v.userID == userID {
			delete(s.all, k)
		}
	}
}

const (
	maxFailures   = 8
	failureWindow = 15 * time.Minute
)

type failures struct {
	count int
	since time.Time
}

// throttle slows password guessing. Keys combine the client address and username,
// so one visitor cannot lock another out.
type throttle struct {
	mu  sync.Mutex
	now model.Clock
	all map[string]failures
}

func newThrottle(now model.Clock) *throttle { return &throttle{now: now, all: map[string]failures{}} }

// attempt counts a try up front, so parallel guesses cannot slip past the limit.
func (t *throttle) attempt(key string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	now := t.now()
	for k, f := range t.all {
		if now.Sub(f.since) >= failureWindow {
			delete(t.all, k)
		}
	}
	f := t.all[key]
	if f.count >= maxFailures {
		return false
	}
	if f.count == 0 {
		f.since = now
	}
	f.count++
	t.all[key] = f
	return true
}

func (t *throttle) clear(key string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.all, key)
}
