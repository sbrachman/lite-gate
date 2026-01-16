package postgres

import (
	"context"
	"log"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var testDB *DB

func TestMain(m *testing.M) {
	// Setup
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://litegate:litegate@localhost:5432/litegate?sslmode=disable"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		log.Fatalf("Unable to parse DATABASE_URL: %v\n", err)
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}

	testDB = &DB{Pool: pool}

	// Run tests
	code := m.Run()

	// Teardown
	pool.Close()
	os.Exit(code)
}
