package inbox

import (
	"sync"
	"time"

	"gorm.io/gorm"
)

// BlockRecord is the GORM model for persisted block entries.
type BlockRecord struct {
	ID              uint      `gorm:"primarykey;autoIncrement"`
	StationUsername string    `gorm:"not null;uniqueIndex:idx_block"`
	ActorURL        string    `gorm:"not null;uniqueIndex:idx_block"`
	CreatedAt       time.Time
}

// BlockStore defines the persistence contract for per-station block lists.
type BlockStore interface {
	Block(stationUsername, actorURL string) error
	Unblock(stationUsername, actorURL string) error
	IsBlocked(stationUsername, actorURL string) (bool, error)
	List(stationUsername string) ([]string, error)
}

// GORMBlockStore is a GORM-backed BlockStore.
type GORMBlockStore struct{ db *gorm.DB }

// NewGORMBlockStore returns a new GORMBlockStore backed by db.
func NewGORMBlockStore(db *gorm.DB) *GORMBlockStore {
	return &GORMBlockStore{db: db}
}

func (g *GORMBlockStore) Block(stationUsername, actorURL string) error {
	rec := BlockRecord{StationUsername: stationUsername, ActorURL: actorURL}
	return g.db.Where(BlockRecord{StationUsername: stationUsername, ActorURL: actorURL}).
		FirstOrCreate(&rec).Error
}

func (g *GORMBlockStore) Unblock(stationUsername, actorURL string) error {
	return g.db.Where("station_username = ? AND actor_url = ?", stationUsername, actorURL).
		Delete(&BlockRecord{}).Error
}

func (g *GORMBlockStore) IsBlocked(stationUsername, actorURL string) (bool, error) {
	var count int64
	err := g.db.Model(&BlockRecord{}).
		Where("station_username = ? AND actor_url = ?", stationUsername, actorURL).
		Count(&count).Error
	return count > 0, err
}

func (g *GORMBlockStore) List(stationUsername string) ([]string, error) {
	var records []BlockRecord
	if err := g.db.Where("station_username = ?", stationUsername).Find(&records).Error; err != nil {
		return nil, err
	}
	urls := make([]string, len(records))
	for i, r := range records {
		urls[i] = r.ActorURL
	}
	return urls, nil
}

// MemoryBlockStore is a thread-safe in-memory BlockStore for tests.
type MemoryBlockStore struct {
	mu      sync.RWMutex
	entries map[string]map[string]struct{} // stationUsername -> set of actorURLs
}

// NewMemoryBlockStore returns a new MemoryBlockStore.
func NewMemoryBlockStore() *MemoryBlockStore {
	return &MemoryBlockStore{entries: make(map[string]map[string]struct{})}
}

func (m *MemoryBlockStore) Block(stationUsername, actorURL string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.entries[stationUsername] == nil {
		m.entries[stationUsername] = make(map[string]struct{})
	}
	m.entries[stationUsername][actorURL] = struct{}{}
	return nil
}

func (m *MemoryBlockStore) Unblock(stationUsername, actorURL string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s, ok := m.entries[stationUsername]; ok {
		delete(s, actorURL)
	}
	return nil
}

func (m *MemoryBlockStore) IsBlocked(stationUsername, actorURL string) (bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	s, ok := m.entries[stationUsername]
	if !ok {
		return false, nil
	}
	_, found := s[actorURL]
	return found, nil
}

func (m *MemoryBlockStore) List(stationUsername string) ([]string, error) {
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
