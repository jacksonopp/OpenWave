// SPDX-License-Identifier: AGPL-3.0-or-later

package channelstore

import (
	"path/filepath"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func openTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := filepath.Join(t.TempDir(), "test.db")
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := db.AutoMigrate(&Station{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

// SC-008: GORMStore Create, List, Delete CRUD cycle over real SQLite.
func TestGORMStore_CRUD(t *testing.T) {
	db := openTestDB(t)
	store := &GORMStore{db: db}

	// Create
	s := Station{
		Username:         "alice",
		Name:             "Alice Radio",
		LicenseTerritory: StringSlice{"US", "CA"},
		RelayPolicy:      "open",
	}
	if err := store.Create(s); err != nil {
		t.Fatalf("Create: %v", err)
	}

	// List
	all, err := store.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(all) != 1 {
		t.Fatalf("expected 1 station, got %d", len(all))
	}
	if all[0].Username != "alice" {
		t.Errorf("expected alice, got %s", all[0].Username)
	}

	// Delete
	if err := store.Delete("alice"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	all, _ = store.List()
	if len(all) != 0 {
		t.Errorf("expected 0 stations after delete, got %d", len(all))
	}
}

// SC-008: StringSlice JSON serialization survives a database round-trip.
func TestGORMStore_StringSliceRoundTrip(t *testing.T) {
	db := openTestDB(t)
	store := &GORMStore{db: db}

	territory := StringSlice{"US", "CA", "*"}
	if err := store.Create(Station{
		Username:         "bob",
		LicenseTerritory: territory,
	}); err != nil {
		t.Fatalf("Create: %v", err)
	}

	all, err := store.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(all) != 1 {
		t.Fatalf("expected 1 station, got %d", len(all))
	}

	got := all[0].LicenseTerritory
	if len(got) != len(territory) {
		t.Fatalf("expected %d territories, got %d", len(territory), len(got))
	}
	for i, want := range territory {
		if got[i] != want {
			t.Errorf("territory[%d]: want %q, got %q", i, want, got[i])
		}
	}
}

// SC-008: duplicate username returns an error.
func TestGORMStore_DuplicateUsername(t *testing.T) {
	db := openTestDB(t)
	store := &GORMStore{db: db}

	s := Station{Username: "carol"}
	if err := store.Create(s); err != nil {
		t.Fatalf("first Create: %v", err)
	}
	if err := store.Create(s); err == nil {
		t.Error("expected error on duplicate username, got nil")
	}
}

// SC-008: StringSlice nil/empty round-trip.
func TestGORMStore_EmptyStringSlice(t *testing.T) {
	db := openTestDB(t)
	store := &GORMStore{db: db}

	if err := store.Create(Station{Username: "dave", LicenseTerritory: nil}); err != nil {
		t.Fatalf("Create: %v", err)
	}
	all, _ := store.List()
	if len(all) != 1 {
		t.Fatalf("expected 1 station")
	}
	// nil/empty is acceptable — just ensure it doesn't panic.
	_ = all[0].LicenseTerritory
}
