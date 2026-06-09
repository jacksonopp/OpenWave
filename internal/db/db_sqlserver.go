// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build ow_sqlserver

package db

import (
	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
)

func init() {
	Register("mssql", func(dsn string) (*gorm.DB, error) {
		return gorm.Open(sqlserver.Open(dsn), gormCfg())
	})
}
