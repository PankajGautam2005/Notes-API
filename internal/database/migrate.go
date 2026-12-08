package database

import (
	"fmt"

	"notes-api/internal/model"

	"gorm.io/gorm"
)

// Migrate brings the database schema up to date. It is safe to run on every
// start.
func Migrate(db *gorm.DB) error {
	// AutoMigrate cannot rename a column: it would add an empty password_hash
	// next to the old one. So rename first, which keeps the stored hashes.
	if db.Migrator().HasColumn(&model.User{}, "password") {
		if err := db.Migrator().RenameColumn(&model.User{}, "password", "password_hash"); err != nil {
			return fmt.Errorf("rename password column: %w", err)
		}
	}

	if err := db.AutoMigrate(&model.User{}, &model.Note{}, &model.RefreshToken{}); err != nil {
		return fmt.Errorf("auto migrate: %w", err)
	}

	// Roles used to be stored in upper case.
	if err := db.Exec("UPDATE users SET role = LOWER(role) WHERE role <> LOWER(role)").Error; err != nil {
		return fmt.Errorf("lower-case roles: %w", err)
	}

	return nil
}
