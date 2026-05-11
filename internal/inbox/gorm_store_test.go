package inbox

import (
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func newTestGORMStore(t *testing.T) *GORMStore {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open in-memory db: %v", err)
	}
	if err := db.AutoMigrate(&FollowerRecord{}); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}
	return NewGORMStore(db)
}

func TestGORMStore_AddAndList(t *testing.T) {
	s := newTestGORMStore(t)

	if err := s.Add("alice", Follower{ActorURL: "https://relay.example/actor", InboxURL: "https://relay.example/inbox"}); err != nil {
		t.Fatalf("Add: %v", err)
	}

	followers, err := s.List("alice")
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(followers) != 1 {
		t.Fatalf("expected 1 follower, got %d", len(followers))
	}
	if followers[0].ActorURL != "https://relay.example/actor" {
		t.Errorf("unexpected ActorURL: %s", followers[0].ActorURL)
	}
	if followers[0].InboxURL != "https://relay.example/inbox" {
		t.Errorf("unexpected InboxURL: %s", followers[0].InboxURL)
	}
}

func TestGORMStore_AddDeduplicate(t *testing.T) {
	s := newTestGORMStore(t)

	f := Follower{ActorURL: "https://relay.example/actor", InboxURL: "https://relay.example/inbox"}
	if err := s.Add("alice", f); err != nil {
		t.Fatalf("first Add: %v", err)
	}
	// Adding the same actor again should not create a duplicate.
	if err := s.Add("alice", f); err != nil {
		t.Fatalf("second Add: %v", err)
	}

	followers, err := s.List("alice")
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(followers) != 1 {
		t.Errorf("expected 1 follower after duplicate add, got %d", len(followers))
	}
}

func TestGORMStore_ListIsolatedByStation(t *testing.T) {
	s := newTestGORMStore(t)

	_ = s.Add("alice", Follower{ActorURL: "https://relay-a.example/actor", InboxURL: "https://relay-a.example/inbox"})
	_ = s.Add("bob", Follower{ActorURL: "https://relay-b.example/actor", InboxURL: "https://relay-b.example/inbox"})

	aliceFollowers, _ := s.List("alice")
	if len(aliceFollowers) != 1 {
		t.Errorf("expected 1 follower for alice, got %d", len(aliceFollowers))
	}

	bobFollowers, _ := s.List("bob")
	if len(bobFollowers) != 1 {
		t.Errorf("expected 1 follower for bob, got %d", len(bobFollowers))
	}
}

func TestGORMStore_Remove(t *testing.T) {
	s := newTestGORMStore(t)

	_ = s.Add("alice", Follower{ActorURL: "https://relay.example/actor", InboxURL: "https://relay.example/inbox"})
	_ = s.Add("alice", Follower{ActorURL: "https://other.example/actor", InboxURL: "https://other.example/inbox"})

	if err := s.Remove("alice", "https://relay.example/actor"); err != nil {
		t.Fatalf("Remove: %v", err)
	}

	followers, _ := s.List("alice")
	if len(followers) != 1 {
		t.Fatalf("expected 1 follower after remove, got %d", len(followers))
	}
	if followers[0].ActorURL != "https://other.example/actor" {
		t.Errorf("wrong follower remaining: %s", followers[0].ActorURL)
	}
}

func TestGORMStore_ListEmpty(t *testing.T) {
	s := newTestGORMStore(t)

	followers, err := s.List("nobody")
	if err != nil {
		t.Fatalf("List on empty store: %v", err)
	}
	if len(followers) != 0 {
		t.Errorf("expected 0 followers, got %d", len(followers))
	}
}

func TestGORMStore_RemoveNonexistent(t *testing.T) {
	s := newTestGORMStore(t)

	// Removing a non-existent follower should not error.
	if err := s.Remove("alice", "https://ghost.example/actor"); err != nil {
		t.Errorf("expected no error removing nonexistent follower, got: %v", err)
	}
}
