package database

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"time"

	_ "github.com/lib/pq"
	"promptory-backend/config"
)

// NewConnection returns a *sql.DB connection to PostgreSQL using the provided Config.
// The connection pool is configured with max 25 open / 5 idle connections per NFR-4.
func NewConnection(cfg config.DatabaseConfig) (*sql.DB, error) {
	dsn := buildDSN(cfg)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("postgres open: %w", err)
	}

	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	// Verify connectivity before returning.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("postgres ping: %w", err)
	}

	return db, nil
}

// buildDSN constructs a PostgreSQL connection string.
// If cfg.URL is set it is used directly; otherwise individual fields are assembled.
func buildDSN(cfg config.DatabaseConfig) string {
	if cfg.URL != "" {
		return cfg.URL
	}
	sslMode := cfg.SSLMode
	if sslMode == "" {
		sslMode = "require"
	}
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Name, sslMode,
	)
}

// HealthCheck verifies the database connection is alive.
func HealthCheck(ctx context.Context, db *sql.DB) error {
	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("postgres health check failed: %w", err)
	}
	return nil
}

// RunMigrations executes SQL migration files found in the directory,
// in lexical order. Files must be named with a numeric prefix (e.g. 001_*.sql).
// Call this once at startup after a successful connection.
func RunMigrations(ctx context.Context, db *sql.DB, dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("read migration dir %q: %w", dir, err)
	}

	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".sql" {
			continue
		}
		path := filepath.Join(dir, e.Name())
		body, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read migration %q: %w", e.Name(), err)
		}
		if _, err := db.ExecContext(ctx, string(body)); err != nil {
			return fmt.Errorf("exec migration %q: %w", e.Name(), err)
		}
	}
	return nil
}

// ParsePostgresURL parses a lib/pq-style connection URL and extracts the database name.
// Used by config loaders that receive the URL from GCP Secret Manager.
func ParsePostgresURL(rawURL string) (host, user, password, dbname, sslmode string, port int, err error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", "", "", "", "", 0, fmt.Errorf("parse postgres url: %w", err)
	}
	host = u.Hostname()
	port = 5432
	if u.Port() != "" {
		port, _ = strconv.Atoi(u.Port()) // safe — url.Parse already validated
	}
	user = u.User.Username()
	password, _ = u.User.Password()
	dbname = u.Path
	if len(dbname) > 0 && dbname[0] == '/' {
		dbname = dbname[1:]
	}
	sslmode = "require"
	return
}