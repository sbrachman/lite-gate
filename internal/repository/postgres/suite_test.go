package postgres

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

var testDB *DB

func TestMain(m *testing.M) {
	ctx := context.Background()

	// Use testcontainers for isolated, repeatable tests
	req := testcontainers.ContainerRequest{
		Image:        "postgres:15-alpine",
		ExposedPorts: []string{"5432/tcp"},
		Env: map[string]string{
			"POSTGRES_USER":     "litegate",
			"POSTGRES_PASSWORD": "litegate",
			"POSTGRES_DB":       "litegate_test",
		},
		WaitingFor: wait.ForLog("database system is ready to accept connections").WithOccurrence(2),
	}

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		log.Fatalf("Failed to start postgres container: %v", err)
	}

	// Get connection details
	host, err := container.Host(ctx)
	if err != nil {
		log.Fatalf("Failed to get container host: %v", err)
	}
	port, err := container.MappedPort(ctx, "5432")
	if err != nil {
		log.Fatalf("Failed to get container port: %v", err)
	}

	dsn := fmt.Sprintf("postgres://litegate:litegate@%s:%s/litegate_test?sslmode=disable", host, port.Port())

	// Wait a bit for postgres to be fully ready
	time.Sleep(1 * time.Second)

	// Connect to database
	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		log.Fatalf("Unable to parse DATABASE_URL: %v", err)
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		log.Fatalf("Unable to create connection pool: %v", err)
	}

	// Retry pinging the database until it's ready
	var pingErr error
	for i := 0; i < 10; i++ {
		pingErr = pool.Ping(ctx)
		if pingErr == nil {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	if pingErr != nil {
		log.Fatalf("Unable to connect to database after retries: %v", pingErr)
	}

	testDB = &DB{
		Pool:     pool,
		Executor: pool,
	}

	// Run migrations
	if err := runMigrations(ctx, pool); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Run tests
	code := m.Run()

	// Teardown
	pool.Close()
	container.Terminate(ctx)
	os.Exit(code)
}

// runMigrations applies all SQL migrations from the migrations folder
func runMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	// Get project root (assuming tests run from project directory)
	migrationsPath := "./migrations"

	// Also try relative path from internal/repository/postgres
	if _, err := os.Stat(migrationsPath); os.IsNotExist(err) {
		migrationsPath = "../../../migrations"
	}

	files, err := filepath.Glob(filepath.Join(migrationsPath, "*.up.sql"))
	if err != nil {
		return fmt.Errorf("failed to find migration files: %w", err)
	}

	if len(files) == 0 {
		return fmt.Errorf("no migration files found in %s", migrationsPath)
	}

	// Sort files to ensure order
	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("failed to read migration %s: %w", file, err)
		}

		_, err = pool.Exec(ctx, string(content))
		if err != nil {
			return fmt.Errorf("failed to execute migration %s: %w", file, err)
		}
	}

	return nil
}
