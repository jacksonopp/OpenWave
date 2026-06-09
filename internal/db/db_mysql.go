// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build ow_mysql

package db

import (
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func init() {
	Register("mysql", func(dsn string) (*gorm.DB, error) {
		return gorm.Open(mysql.Open(dsn), gormCfg())
	})
}
