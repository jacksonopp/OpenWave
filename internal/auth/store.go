package auth

import (
	"fmt"
	"sync"
	"time"

	"gorm.io/gorm"
)

// Store defines the persistence contract for user accounts, ownership links,
// and refresh tokens.
type Store interface {
	// User management
	CreateUser(username, passwordHash, role string) (*UserRecord, error)
	GetUserByUsername(username string) (*UserRecord, error)
	GetUserByID(id uint) (*UserRecord, error)
	HasSuperadmin() (bool, error)

	// Station ownership
	AddStationOwnership(userID uint, stationUsername string) error
	IsStationOwner(userID uint, stationUsername string) (bool, error)
	StationsForUser(userID uint) ([]string, error)

	// Refresh tokens
	StoreRefreshToken(userID uint, tokenHash string, expiresAt time.Time) error
	ValidateRefreshToken(tokenHash string) (*RefreshTokenRecord, error)
	RevokeRefreshToken(tokenHash string) error
}

// GORMStore is a GORM-backed Store.
type GORMStore struct{ db *gorm.DB }

// NewGORMStore returns a new GORMStore backed by db.
func NewGORMStore(db *gorm.DB) *GORMStore {
	return &GORMStore{db: db}
}

func (g *GORMStore) CreateUser(username, passwordHash, role string) (*UserRecord, error) {
	rec := UserRecord{Username: username, PasswordHash: passwordHash, Role: role}
	if err := g.db.Create(&rec).Error; err != nil {
		return nil, err
	}
	return &rec, nil
}

func (g *GORMStore) GetUserByUsername(username string) (*UserRecord, error) {
	var rec UserRecord
	if err := g.db.Where("username = ?", username).First(&rec).Error; err != nil {
		return nil, err
	}
	return &rec, nil
}

func (g *GORMStore) GetUserByID(id uint) (*UserRecord, error) {
	var rec UserRecord
	if err := g.db.First(&rec, id).Error; err != nil {
		return nil, err
	}
	return &rec, nil
}

func (g *GORMStore) HasSuperadmin() (bool, error) {
	var count int64
	err := g.db.Model(&UserRecord{}).Where("role = ?", RoleSuperadmin).Count(&count).Error
	return count > 0, err
}

func (g *GORMStore) AddStationOwnership(userID uint, stationUsername string) error {
	rec := UserStationRecord{UserID: userID, StationUsername: stationUsername}
	return g.db.Where(UserStationRecord{UserID: userID, StationUsername: stationUsername}).
		FirstOrCreate(&rec).Error
}

func (g *GORMStore) IsStationOwner(userID uint, stationUsername string) (bool, error) {
	var count int64
	err := g.db.Model(&UserStationRecord{}).
		Where("user_id = ? AND station_username = ?", userID, stationUsername).
		Count(&count).Error
	return count > 0, err
}

func (g *GORMStore) StationsForUser(userID uint) ([]string, error) {
	var records []UserStationRecord
	if err := g.db.Where("user_id = ?", userID).Find(&records).Error; err != nil {
		return nil, err
	}
	out := make([]string, len(records))
	for i, r := range records {
		out[i] = r.StationUsername
	}
	return out, nil
}

func (g *GORMStore) StoreRefreshToken(userID uint, tokenHash string, expiresAt time.Time) error {
	rec := RefreshTokenRecord{
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
	}
	return g.db.Create(&rec).Error
}

func (g *GORMStore) ValidateRefreshToken(tokenHash string) (*RefreshTokenRecord, error) {
	var rec RefreshTokenRecord
	if err := g.db.Where("token_hash = ? AND revoked = ? AND expires_at > ?",
		tokenHash, false, time.Now()).First(&rec).Error; err != nil {
		return nil, err
	}
	return &rec, nil
}

func (g *GORMStore) RevokeRefreshToken(tokenHash string) error {
	return g.db.Model(&RefreshTokenRecord{}).
		Where("token_hash = ?", tokenHash).
		Update("revoked", true).Error
}

// MemoryStore is a thread-safe in-memory Store for tests.
type MemoryStore struct {
	mu            sync.RWMutex
	users         []UserRecord
	ownership     []UserStationRecord
	refreshTokens []RefreshTokenRecord
	nextUserID    uint
	nextTokenID   uint
}

// NewMemoryStore returns a new MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{nextUserID: 1, nextTokenID: 1}
}

func (m *MemoryStore) CreateUser(username, passwordHash, role string) (*UserRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, u := range m.users {
		if u.Username == username {
			return nil, fmt.Errorf("auth: username %q already exists", username)
		}
	}
	rec := UserRecord{
		ID:           m.nextUserID,
		Username:     username,
		PasswordHash: passwordHash,
		Role:         role,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	m.nextUserID++
	m.users = append(m.users, rec)
	return &rec, nil
}

func (m *MemoryStore) GetUserByUsername(username string) (*UserRecord, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, u := range m.users {
		if u.Username == username {
			cp := u
			return &cp, nil
		}
	}
	return nil, fmt.Errorf("auth: user %q not found", username)
}

func (m *MemoryStore) GetUserByID(id uint) (*UserRecord, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, u := range m.users {
		if u.ID == id {
			cp := u
			return &cp, nil
		}
	}
	return nil, fmt.Errorf("auth: user %d not found", id)
}

func (m *MemoryStore) HasSuperadmin() (bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, u := range m.users {
		if u.Role == RoleSuperadmin {
			return true, nil
		}
	}
	return false, nil
}

func (m *MemoryStore) AddStationOwnership(userID uint, stationUsername string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, o := range m.ownership {
		if o.UserID == userID && o.StationUsername == stationUsername {
			return nil
		}
	}
	m.ownership = append(m.ownership, UserStationRecord{UserID: userID, StationUsername: stationUsername})
	return nil
}

func (m *MemoryStore) IsStationOwner(userID uint, stationUsername string) (bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, o := range m.ownership {
		if o.UserID == userID && o.StationUsername == stationUsername {
			return true, nil
		}
	}
	return false, nil
}

func (m *MemoryStore) StationsForUser(userID uint) ([]string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []string
	for _, o := range m.ownership {
		if o.UserID == userID {
			out = append(out, o.StationUsername)
		}
	}
	return out, nil
}

func (m *MemoryStore) StoreRefreshToken(userID uint, tokenHash string, expiresAt time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.refreshTokens = append(m.refreshTokens, RefreshTokenRecord{
		ID:        m.nextTokenID,
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
		CreatedAt: time.Now(),
	})
	m.nextTokenID++
	return nil
}

func (m *MemoryStore) ValidateRefreshToken(tokenHash string) (*RefreshTokenRecord, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	now := time.Now()
	for _, t := range m.refreshTokens {
		if t.TokenHash == tokenHash && !t.Revoked && t.ExpiresAt.After(now) {
			cp := t
			return &cp, nil
		}
	}
	return nil, fmt.Errorf("auth: refresh token not found or expired")
}

func (m *MemoryStore) RevokeRefreshToken(tokenHash string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, t := range m.refreshTokens {
		if t.TokenHash == tokenHash {
			m.refreshTokens[i].Revoked = true
			return nil
		}
	}
	return fmt.Errorf("auth: refresh token not found")
}
