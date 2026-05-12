package inbox

import (
	"sync"
	"time"

	"gorm.io/gorm"
)

// AllowlistRecord is the GORM model for persisted allowlist entries.
type AllowlistRecord struct {
	ID              uint      `gorm:"primarykey;autoIncrement"`
	StationUsername string    `gorm:"not null;uniqueIndex:idx_allowlist"`
	ActorURL        string    `gorm:"not null;uniqueIndex:idx_allowlist"`
	CreatedAt       time.Time
}

// AllowlistStore defines the persistence contract for per-station allowlists.
type AllowlistStore interface {
	Add(stationUsername, actorURL string) error
	Remove(stationUsername, actorURL string) error
	Contains(stationUsername, actorURL string) (bool, error)
	List(stationUsername string) ([]string, error)
}

// GORMAllowlistStore is a GORM-backed AllowlistStore.
type GORMAllowlistStore struct{ db *gorm.DB }

// NewAllowlistStore returns a new GORMAllowlistStore backed by db.
func NewAllowlistStore(db *gorm.DB) *GORMAllowlistStore {
	return &GORMAllowlistStore{db: db}
}

func (g *GORMAllowlistStore) Add(stationUsername, actorURL string) error {
	rec := AllowlistRecord{StationUsername: stationUsername, ActorURL: actorURL}
	return g.db.Where(AllowlistRecord{StationUsername: stationUsername, ActorURL: actorURL}).
		FirstOrCreate(&rec).Error
}

func (g *GORMAllowlistStore) Remove(stationUsername, actorURL string) error {
	return g.db.Where("station_username = ? AND actor_url = ?", stationUsername, actorURL).
		Delete(&AllowlistRecord{}).Error
}

func (g *GORMAllowlistStore) Contains(stationUsername, actorURL string) (bool, error) {
	var count int64
	err := g.db.Model(&AllowlistRecord{}).
		Where("station_username = ? AND actor_url = ?", stationUsername, actorURL).
		Count(&count).Error
	return count > 0, err
}

func (g *GORMAllowlistStore) List(stationUsername string) ([]string, error) {
	var records []AllowlistRecord
	if err := g.db.Where("station_username = ?", stationUsername).Find(&records).Error; err != nil {
		return nil, err
	}
	urls := make([]string, len(records))
	for i, r := range records {
		urls[i] = r.ActorURL
	}
	return urls, nil
}

// MemoryAllowlistStore is a thread-safe in-memory AllowlistStore for tests.
type MemoryAllowlistStore struct {
	mu      sync.RWMutex
	entries map[string]map[string]struct{} // stationUsername -> set of actorURLs
}

// NewMemoryAllowlistStore returns a new MemoryAllowlistStore.
func NewMemoryAllowlistStore() *MemoryAllowlistStore {
	return &MemoryAllowlistStore{entries: make(map[string]map[string]struct{})}
}

func (m *MemoryAllowlistStore) Add(stationUsername, actorURL string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.entries[stationUsername] == nil {
		m.entries[stationUsername] = make(map[string]struct{})
	}
	m.entries[stationUsername][actorURL] = struct{}{}
	return nil
}

func (m *MemoryAllowlistStore) Remove(stationUsername, actorURL string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s, ok := m.entries[stationUsername]; ok {
		delete(s, actorURL)
	}
	return nil
}

func (m *MemoryAllowlistStore) Contains(stationUsername, actorURL string) (bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	s, ok := m.entries[stationUsername]
	if !ok {
		return false, nil
	}
	_, found := s[actorURL]
	return found, nil
}

func (m *MemoryAllowlistStore) List(stationUsername string) ([]string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	s, ok := m.entries[stationUsername]
	if !ok {
		return nil, nil
	}
	urls := make([]string, 0, len(s))
	for u := range s {
		urls = append(urls, u)
	}
	return urls, nil
}
