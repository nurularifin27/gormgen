package dbconn

import (
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Connect membuat koneksi GORM berdasarkan driver dan DSN.
// Driver yang didukung: postgres | postgresql | pgx | mysql | sqlite | sqlite3
func Connect(driver, dsn string) (*gorm.DB, error) {
	cfg := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	}

	switch driver {
	case "postgres", "postgresql", "pgx":
		return gorm.Open(postgres.Open(dsn), cfg)
	case "mysql", "mariadb":
		return gorm.Open(mysql.Open(dsn), cfg)
	case "sqlite", "sqlite3":
		return gorm.Open(sqlite.Open(dsn), cfg)
	default:
		return nil, fmt.Errorf(
			"driver tidak dikenal: %q — pilihan yang tersedia: postgres, mysql, sqlite",
			driver,
		)
	}
}
