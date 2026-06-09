// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build ow_postgres

package db

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func init() {
	Register("postgres", func(dsn string) (*gorm.DB, error) {
		return gorm.Open(postgres.Open(dsn), gormCfg())
	})
}
