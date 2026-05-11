package inbox

import "sync"

// Store defines the persistence contract for followers per station.
type Store interface {
	Add(username string, f Follower) error
	List(username string) ([]Follower, error)
	Remove(username, actorURL string) error
}

// MemoryStore is a thread-safe in-memory Store.
type MemoryStore struct {
	mu        sync.RWMutex
	followers map[string][]Follower // key: station username
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		followers: make(map[string][]Follower),
	}
}

// NewFollowerStore returns a new MemoryStore. Kept for backward compatibility.
func NewFollowerStore() *MemoryStore {
	return NewMemoryStore()
}

// Add appends a follower for the given station. Duplicate ActorURLs are not deduplicated.
func (s *MemoryStore) Add(username string, f Follower) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.followers[username] = append(s.followers[username], f)
	return nil
}

// List returns a copy of the follower list for the given station.
func (s *MemoryStore) List(username string) ([]Follower, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	src := s.followers[username]
	if len(src) == 0 {
		return nil, nil
	}
	out := make([]Follower, len(src))
	copy(out, src)
	return out, nil
}

// Remove deletes the follower with the given actorURL from the given station's list.
func (s *MemoryStore) Remove(username, actorURL string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	existing := s.followers[username]
	filtered := existing[:0]
	for _, f := range existing {
		if f.ActorURL != actorURL {
			filtered = append(filtered, f)
		}
	}
	s.followers[username] = filtered
	return nil
}
