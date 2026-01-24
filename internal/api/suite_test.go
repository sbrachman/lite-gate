package api

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/litegate/lite-gate/internal/repository/postgres"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

var (
	testDBPool *pgxpool.Pool
	dbName     = "testdb"
	dbUser     = "user"
	dbPassword = "password"
)

func TestMain(m *testing.M) {
	ctx := context.Background()

	// 1. Start Postgres Container
	pgContainer, err := tcpostgres.Run(ctx,
		"postgres:15-alpine",
		tcpostgres.WithDatabase(dbName),
		tcpostgres.WithUsername(dbUser),
		tcpostgres.WithPassword(dbPassword),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(60*time.Second)),
	)
	if err != nil {
		log.Fatalf("failed to start postgres container: %v", err)
	}

	// 2. Get Connection String
	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		log.Fatalf("failed to get connection string: %v", err)
	}

	// 3. Wait for DB to be truly ready (sometimes log message is early)
	config, err := pgxpool.ParseConfig(connStr)
	if err != nil {
		log.Fatalf("failed to parse config: %v", err)
	}

	var pool *pgxpool.Pool
	for i := 0; i < 10; i++ {
		pool, err = pgxpool.NewWithConfig(ctx, config)
		if err == nil {
			if err = pool.Ping(ctx); err == nil {
				break
			}
		}
		time.Sleep(1 * time.Second)
	}
	if err != nil {
		log.Fatalf("failed to connect to db after retries: %v", err)
	}
	pool.Close()

	// 4. Run Migrations
	// Assuming running from internal/api, migrations are at ../../migrations
	wd, _ := os.Getwd()
	migrationsPath := filepath.Join(wd, "../../migrations")

	migrator, err := migrate.New(
		"file://"+migrationsPath,
		connStr,
	)
	if err != nil {
		// Try absolute path if relative fails (depending on where test is run from)
		// For now fail hard
		log.Fatalf("failed to create migrate instance: %v (path: %s)", err, migrationsPath)
	}
	if err := migrator.Up(); err != nil && err != migrate.ErrNoChange {
		log.Fatalf("failed to run migrations: %v", err)
	}

	// 5. Initialize PGX Pool
	config, err = pgxpool.ParseConfig(connStr)
	if err != nil {
		log.Fatalf("failed to parse config: %v", err)
	}
	testDBPool, err = pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		log.Fatalf("failed to connect to db: %v", err)
	}

	// 5. Run Tests
	code := m.Run() // Note: variable shadowing m (migrate) but that's fine here, or rename migrate instance

	// 6. Cleanup
	testDBPool.Close()
	if err := pgContainer.Terminate(ctx); err != nil {
		log.Printf("failed to terminate container: %v", err)
	}

	os.Exit(code)
}

// GetTestDB returns a repo factory with a CLEAN database
func GetTestDB(t *testing.T) *postgres.Repositories {
	t.Helper()

	// Truncate tables to ensure clean state
	// Order matters due to foreign keys
	tables := []string{
		"audit_logs",
		"rule_segments",
		"segment_rules",
		"rules",
		"flag_environments",
		"flags",
		"project_members",
		"organization_members",
		"segments",
		"environments",
		"projects",
		"organizations",
		"users",
	}

	for _, table := range tables {
		_, err := testDBPool.Exec(context.Background(), fmt.Sprintf("TRUNCATE TABLE %s CASCADE", table))
		if err != nil {
			t.Fatalf("failed to truncate table %s: %v", table, err)
		}
	}

	return postgres.NewRepositories(&postgres.DB{Pool: testDBPool, Executor: testDBPool})
}
