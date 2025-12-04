// Package testutil provides test helpers and database utilities.
package testutil

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	postgresmodule "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	postgresdriver "gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/todo-cursor/internal/models"
)

// TestDB holds the database connection and cleanup function for tests.
type TestDB struct {
	DB      *gorm.DB
	Cleanup func()
}

// SetupTestDB creates a PostgreSQL container for integration testing.
// Returns a GORM database connection and a cleanup function.
// The cleanup function should be called with defer.
func SetupTestDB(t *testing.T) *TestDB {
	t.Helper()
	ctx := context.Background()

	// Create PostgreSQL container
	pgContainer, err := postgresmodule.Run(ctx,
		"postgres:15-alpine",
		postgresmodule.WithDatabase("testdb"),
		postgresmodule.WithUsername("postgres"),
		postgresmodule.WithPassword("postgres"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(60*time.Second),
		),
	)
	if err != nil {
		t.Fatalf("Failed to start PostgreSQL container: %v", err)
	}

	// Cleanup function
	cleanup := func() {
		if err := pgContainer.Terminate(ctx); err != nil {
			t.Logf("Failed to terminate container: %v", err)
		}
	}

	// Get connection string
	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		cleanup()
		t.Fatalf("Failed to get connection string: %v", err)
	}

	// Connect using GORM with minimal logging
	db, err := gorm.Open(postgresdriver.Open(connStr), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		cleanup()
		t.Fatalf("Failed to connect to database: %v", err)
	}

	// Run migrations
	if err := db.AutoMigrate(&models.Todo{}); err != nil {
		cleanup()
		t.Fatalf("Failed to run migrations: %v", err)
	}

	return &TestDB{
		DB:      db,
		Cleanup: cleanup,
	}
}

// TruncateTables truncates specified tables in reverse dependency order.
// Use with defer after SetupTestDB to clean up test data.
func TruncateTables(db *gorm.DB, tables ...string) {
	// Truncate in reverse order (children before parents)
	for i := len(tables) - 1; i >= 0; i-- {
		db.Exec(fmt.Sprintf("TRUNCATE TABLE %s CASCADE", tables[i]))
	}
}

// TruncateAllTables truncates all application tables.
func TruncateAllTables(db *gorm.DB) {
	TruncateTables(db, "todos")
}
