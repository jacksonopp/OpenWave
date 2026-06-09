// SPDX-License-Identifier: AGPL-3.0-or-later

package db

import (
	"path/filepath"
	"testing"
)

// SC-008: "sqlite" driver is always available and opens a real database.
func TestOpen_SQLite(t *testing.T) {
	dsn := filepath.Join(t.TempDir(), "test.db")
	db, err := Open("sqlite", dsn)
	if err != nil {
		t.Fatalf("Open(sqlite): %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("db.DB(): %v", err)
	}
	if err := sqlDB.Ping(); err != nil {
		t.Fatalf("Ping: %v", err)
	}
}

// SC-008: unsupported driver returns an error.
func TestOpen_UnsupportedDriver(t *testing.T) {
	_, err := Open("nonexistent", "dsn")
	if err == nil {
		t.Error("expected error for unsupported driver, got nil")
	}
}

// SC-008: default build must NOT register postgres, mysql, or mssql.
func TestDefaultBuild_NoExternalDrivers(t *testing.T) {
	for _, name := range []string{"postgres", "mysql", "mssql"} {
		mu.RLock()
		_, ok := driverMap[name]
		mu.RUnlock()
		if ok {
			t.Errorf("driver %q must not be registered in the default (untagged) build", name)
		}
	}
}
