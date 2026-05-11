package inbox

import "gorm.io/gorm"

// FollowerRecord is the GORM model for persisted followers.
type FollowerRecord struct {
	ID              uint   `gorm:"primarykey;autoIncrement"`
	StationUsername string `gorm:"not null;index:idx_station_actor,unique"`
	ActorURL        string `gorm:"not null;index:idx_station_actor,unique"`
	InboxURL        string `gorm:"not null"`
}

// GORMStore is a GORM-backed implementation of Store.
type GORMStore struct{ db *gorm.DB }

// NewGORMStore returns a new GORMStore backed by db.
func NewGORMStore(db *gorm.DB) *GORMStore {
	return &GORMStore{db: db}
}

// Add inserts a follower record, ignoring duplicates (same station + actor).
func (g *GORMStore) Add(username string, f Follower) error {
	rec := FollowerRecord{
		StationUsername: username,
		ActorURL:        f.ActorURL,
		InboxURL:        f.InboxURL,
	}
	return g.db.Where(FollowerRecord{StationUsername: username, ActorURL: f.ActorURL}).
		FirstOrCreate(&rec).Error
}

// List returns all followers for the given station username.
func (g *GORMStore) List(username string) ([]Follower, error) {
	var records []FollowerRecord
	if err := g.db.Where("station_username = ?", username).Find(&records).Error; err != nil {
		return nil, err
	}
	followers := make([]Follower, len(records))
	for i, r := range records {
		followers[i] = Follower{ActorURL: r.ActorURL, InboxURL: r.InboxURL}
	}
	return followers, nil
}

// Remove deletes the follower with the given actorURL from the given station.
func (g *GORMStore) Remove(username, actorURL string) error {
	return g.db.Where("station_username = ? AND actor_url = ?", username, actorURL).
		Delete(&FollowerRecord{}).Error
}
