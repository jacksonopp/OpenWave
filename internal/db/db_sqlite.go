// SPDX-License-Identifier: AGPL-3.0-or-later

package db

import (
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func init() {
	Register("sqlite", func(dsn string) (*gorm.DB, error) {
		return gorm.Open(sqlite.Open(dsn), gormCfg())
	})
}
