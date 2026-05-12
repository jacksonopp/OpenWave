package registration

import (
	"fmt"
	"sync"
	"time"

	"gorm.io/gorm"
)

const (
	StatusPending  = "pending"
	StatusApproved = "approved"
	StatusRejected = "rejected"
)

// RegistrationRecord is the GORM model for pending broadcaster registrations.
type RegistrationRecord struct {
	ID           uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Username     string    `gorm:"uniqueIndex;not null"     json:"username"`
	DisplayName  string    `json:"display_name"`
	Summary      string    `json:"summary"`
	Status       string    `gorm:"default:'pending'"        json:"status"`
	PasswordHash string    `gorm:"default:''"               json:"-"` // stored for approval flow; empty for admin-created
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Store defines the persistence contract for broadcaster registration requests.
type Store interface {
	Create(username, displayName, summary string) (*RegistrationRecord, error)
	CreateWithPassword(username, displayName, summary, passwordHash string) (*RegistrationRecord, error)
	List() ([]RegistrationRecord, error)
	ListByStatus(status string) ([]RegistrationRecord, error)
	Get(id uint) (*RegistrationRecord, error)
	UpdateStatus(id uint, status string) error
}

// GORMStore is a GORM-backed Store.
type GORMStore struct{ db *gorm.DB }

// NewGORMStore returns a new GORMStore backed by db.
func NewGORMStore(db *gorm.DB) *GORMStore {
	return &GORMStore{db: db}
}

func (g *GORMStore) Create(username, displayName, summary string) (*RegistrationRecord, error) {
	return g.CreateWithPassword(username, displayName, summary, "")
}

func (g *GORMStore) CreateWithPassword(username, displayName, summary, passwordHash string) (*RegistrationRecord, error) {
	rec := RegistrationRecord{
		Username:     username,
		DisplayName:  displayName,
		Summary:      summary,
		Status:       StatusPending,
		PasswordHash: passwordHash,
	}
	if err := g.db.Create(&rec).Error; err != nil {
		return nil, err
	}
	return &rec, nil
}

func (g *GORMStore) List() ([]RegistrationRecord, error) {
	var records []RegistrationRecord
	if err := g.db.Find(&records).Error; err != nil {
		return nil, err
	}
	return records, nil
}

func (g *GORMStore) ListByStatus(status string) ([]RegistrationRecord, error) {
	var records []RegistrationRecord
	if err := g.db.Where("status = ?", status).Find(&records).Error; err != nil {
		return nil, err
	}
	return records, nil
}

func (g *GORMStore) Get(id uint) (*RegistrationRecord, error) {
	var rec RegistrationRecord
	if err := g.db.First(&rec, id).Error; err != nil {
		return nil, err
	}
	return &rec, nil
}

func (g *GORMStore) UpdateStatus(id uint, status string) error {
	return g.db.Model(&RegistrationRecord{}).Where("id = ?", id).Update("status", status).Error
}

// MemoryStore is a thread-safe in-memory Store for tests.
type MemoryStore struct {
	mu      sync.RWMutex
	records []RegistrationRecord
	nextID  uint
}

// NewMemoryStore returns a new MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{nextID: 1}
}

func (m *MemoryStore) Create(username, displayName, summary string) (*RegistrationRecord, error) {
	return m.CreateWithPassword(username, displayName, summary, "")
}

func (m *MemoryStore) CreateWithPassword(username, displayName, summary, passwordHash string) (*RegistrationRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, r := range m.records {
		if r.Username == username {
			return nil, fmt.Errorf("registration: username %q already exists", username)
		}
	}
	rec := RegistrationRecord{
		ID:           m.nextID,
		Username:     username,
		DisplayName:  displayName,
		Summary:      summary,
		Status:       StatusPending,
		PasswordHash: passwordHash,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	m.nextID++
	m.records = append(m.records, rec)
	return &rec, nil
}

func (m *MemoryStore) List() ([]RegistrationRecord, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]RegistrationRecord, len(m.records))
	copy(out, m.records)
	return out, nil
}

func (m *MemoryStore) ListByStatus(status string) ([]RegistrationRecord, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []RegistrationRecord
	for _, r := range m.records {
		if r.Status == status {
			out = append(out, r)
		}
	}
	return out, nil
}

func (m *MemoryStore) Get(id uint) (*RegistrationRecord, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, r := range m.records {
		if r.ID == id {
			r2 := r
			return &r2, nil
		}
	}
	return nil, fmt.Errorf("registration: record %d not found", id)
}

func (m *MemoryStore) UpdateStatus(id uint, status string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, r := range m.records {
		if r.ID == id {
			m.records[i].Status = status
			m.records[i].UpdatedAt = time.Now()
			return nil
		}
	}
	return fmt.Errorf("registration: record %d not found", id)
}
