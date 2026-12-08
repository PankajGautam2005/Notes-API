package database_test

import (
	"testing"

	"notes-api/internal/database"
	"notes-api/internal/model"
	"notes-api/internal/testdb"
)

// A database from before Chapter 17 must keep its users.
func TestMigrateUpgradesOldUsersTable(t *testing.T) {
	db, _ := testdb.New(t)

	oldSchema := `CREATE TABLE users (
		id bigserial PRIMARY KEY, name text NOT NULL, email text NOT NULL,
		password text NOT NULL, role text NOT NULL DEFAULT 'USER', created_at timestamptz)`
	if err := db.Exec(oldSchema).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO users (name, email, password, role) VALUES ('A', 'a@x.test', 'old-hash', 'ADMIN')").Error; err != nil {
		t.Fatal(err)
	}

	// Running twice shows it is safe on every start.
	for range 2 {
		if err := database.Migrate(db); err != nil {
			t.Fatalf("migrate: %v", err)
		}
	}

	var user model.User
	if err := db.First(&user).Error; err != nil {
		t.Fatal(err)
	}

	if user.PasswordHash != "old-hash" || user.Role != model.RoleAdmin {
		t.Errorf("hash, role = %q, %q", user.PasswordHash, user.Role)
	}
}
