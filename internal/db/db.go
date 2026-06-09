// SPDX-License-Identifier: AGPL-3.0-or-later

package db

import (
	"fmt"
	"sync"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// opener is the function signature each driver registers.
type opener func(dsn string) (*gorm.DB, error)

var (
	mu        sync.RWMutex
	driverMap = map[string]opener{}
)

// Register registers a driver by name. Called from driver init() functions.
func Register(name string, fn opener) {
	mu.Lock()
	defer mu.Unlock()
	driverMap[name] = fn
}

// Open returns a *gorm.DB for the given driver and DSN.
// Available drivers depend on build tags; "sqlite" is always available.
func Open(driver, dsn string) (*gorm.DB, error) {
	mu.RLock()
	fn, ok := driverMap[driver]
	mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("db: unsupported driver %q", driver)
	}
	return fn(dsn)
}

// Migrate runs AutoMigrate for all given models.
func Migrate(db *gorm.DB, models ...interface{}) error {
	return db.AutoMigrate(models...)
}

// gormCfg returns the shared GORM config (silent logger).
func gormCfg() *gorm.Config {
	return &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)}
}
