package registration

import (
	"testing"
)

func TestMemoryStoreCreate(t *testing.T) {
	s := NewMemoryStore()
	rec, err := s.Create("testuser", "Test User", "A test broadcaster")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.ID == 0 {
		t.Error("expected non-zero ID")
	}
	if rec.Status != StatusPending {
		t.Errorf("expected status %q, got %q", StatusPending, rec.Status)
	}
	if rec.Username != "testuser" {
		t.Errorf("unexpected username: %s", rec.Username)
	}
}

func TestMemoryStoreCreateDuplicate(t *testing.T) {
	s := NewMemoryStore()
	if _, err := s.Create("testuser", "Test User", ""); err != nil {
		t.Fatalf("unexpected error on first create: %v", err)
	}
	if _, err := s.Create("testuser", "Test User 2", ""); err == nil {
		t.Error("expected error on duplicate username, got nil")
	}
}

func TestMemoryStoreList(t *testing.T) {
	s := NewMemoryStore()
	s.Create("user1", "User One", "") //nolint:errcheck
	s.Create("user2", "User Two", "") //nolint:errcheck
	records, err := s.List()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(records) != 2 {
		t.Errorf("expected 2 records, got %d", len(records))
	}
}

func TestMemoryStoreListByStatus(t *testing.T) {
	s := NewMemoryStore()
	s.Create("pending-user", "Pending", "")   //nolint:errcheck
	rec, _ := s.Create("approved-user", "Approved", "")
	s.UpdateStatus(rec.ID, StatusApproved) //nolint:errcheck

	pending, err := s.ListByStatus(StatusPending)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(pending) != 1 || pending[0].Username != "pending-user" {
		t.Errorf("expected 1 pending record, got %d", len(pending))
	}

	approved, err := s.ListByStatus(StatusApproved)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(approved) != 1 || approved[0].Username != "approved-user" {
		t.Errorf("expected 1 approved record, got %d", len(approved))
	}
}

func TestMemoryStoreUpdateStatus(t *testing.T) {
	s := NewMemoryStore()
	rec, _ := s.Create("testuser", "Test", "")
	if err := s.UpdateStatus(rec.ID, StatusApproved); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	updated, err := s.Get(rec.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if updated.Status != StatusApproved {
		t.Errorf("expected status %q, got %q", StatusApproved, updated.Status)
	}
}

func TestMemoryStoreGetNotFound(t *testing.T) {
	s := NewMemoryStore()
	if _, err := s.Get(999); err == nil {
		t.Error("expected error for missing ID, got nil")
	}
}
