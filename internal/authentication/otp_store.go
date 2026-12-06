package authentication

import (
	"sync"
	"time"
)

type storedLoginCode struct {
	code      string
	expiresAt time.Time
}

// loginCodeStore keeps one login code per user_id in process memory.
// A later table can replace this store without changing the HTTP contract.
type loginCodeStore struct {
	mu     sync.Mutex
	byUser map[string]storedLoginCode
}

func newLoginCodeStore() *loginCodeStore {
	return &loginCodeStore{byUser: map[string]storedLoginCode{}}
}

func (s *loginCodeStore) Save(userID, code string, expiresAt time.Time) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.byUser[userID] = storedLoginCode{code: code, expiresAt: expiresAt}
}

// Match reports whether code is the current code for userID.
// A matching code is removed. An expired match is removed and reported as expired.
func (s *loginCodeStore) Match(userID, code string, now time.Time) (matched bool, expired bool) {
	if s == nil {
		return false, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	row, ok := s.byUser[userID]
	if !ok || row.code != code {
		return false, false
	}
	delete(s.byUser, userID)
	if now.After(row.expiresAt) {
		return false, true
	}
	return true, false
}
