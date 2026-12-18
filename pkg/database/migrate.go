package database

import (
	"fmt"

	"gorm.io/gorm"
)

// AutoMigrate runs GORM AutoMigrate on the PostgreSQL database.
func AutoMigrate(db *gorm.DB, models ...any) error {
	if db == nil {
		return fmt.Errorf("database connection is nil")
	}
	if len(models) == 0 {
		return fmt.Errorf("no models provided for migration")
	}

	return db.AutoMigrate(models...)
}
