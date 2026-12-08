// Package testdb gives integration tests a real, empty PostgreSQL database.
package testdb

import (
	"fmt"
	"testing"
	"time"

	"notes-api/internal/config"
	"notes-api/internal/database"

	"github.com/joho/godotenv"
	"gorm.io/gorm"
)

// New creates a temporary database on the server named in .env (start it with
// "docker compose up -d") and drops it when the test ends. Your own data is
// not touched. The test is skipped with -short.
//
// Call it from a package two folders below the project root, such as
// internal/repository.
func New(t *testing.T) (*gorm.DB, *config.Config) {
	t.Helper()

	if testing.Short() {
		t.Skip("skipping PostgreSQL integration test in short mode")
	}

	// Variables already set in the environment win over the file.
	_ = godotenv.Load("../../.env")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	admin := connect(t, cfg)

	// The name is generated here, so it is safe to put into the statement.
	name := fmt.Sprintf("notes_test_%d", time.Now().UnixNano())
	if err := admin.Exec("CREATE DATABASE " + name).Error; err != nil {
		t.Fatalf("create test database: %v", err)
	}

	// Cleanups run in reverse order: the test connection closes first.
	t.Cleanup(func() {
		if err := admin.Exec("DROP DATABASE " + name + " WITH (FORCE)").Error; err != nil {
			t.Errorf("drop test database: %v", err)
		}
	})

	testCfg := *cfg
	testCfg.DBName = name

	return connect(t, &testCfg), &testCfg
}

func connect(t *testing.T, cfg *config.Config) *gorm.DB {
	t.Helper()

	db, err := database.Connect(cfg)
	if err != nil {
		t.Fatalf("connect (is PostgreSQL running? try: docker compose up -d): %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })

	return db
}
