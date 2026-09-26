package testdb

import (
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/lib/pq"
	migrate "github.com/rubenv/sql-migrate"
)

type PostgreSQLConfig struct {
	Host, Username, Password, DBName, SSLMode string
	Port                                      int
}

// PreparePostgreSQL creates and migrates a dedicated test database. Refusing
// non-test names prevents integration-test cleanup from truncating development
// or production-shaped databases.
func PreparePostgreSQL(cfg PostgreSQLConfig, migrationsPath string) error {
	if !strings.HasSuffix(cfg.DBName, "_test") {
		return fmt.Errorf("refusing to use non-test database %q", cfg.DBName)
	}
	sslmode := cfg.SSLMode
	if sslmode == "" {
		sslmode = "disable"
	}
	admin, err := sql.Open("postgres", dsn(cfg, "postgres", sslmode))
	if err != nil {
		return err
	}
	defer admin.Close()
	if err := admin.Ping(); err != nil {
		return err
	}
	var exists bool
	if err := admin.QueryRow(`SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)`, cfg.DBName).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		if _, err := admin.Exec(`CREATE DATABASE ` + pq.QuoteIdentifier(cfg.DBName)); err != nil {
			var pgErr *pq.Error
			if !errors.As(err, &pgErr) || (pgErr.Code != "42P04" && pgErr.Code != "23505") {
				return err
			}
		}
	}

	db, err := sql.Open("postgres", dsn(cfg, cfg.DBName, sslmode))
	if err != nil {
		return err
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		return err
	}
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return fmt.Errorf("resolve repository root")
	}
	repositoryRoot := filepath.Clean(filepath.Join(filepath.Dir(file), "../.."))
	_, err = migrate.Exec(db, "postgres", &migrate.FileMigrationSource{
		Dir: filepath.Join(repositoryRoot, migrationsPath),
	}, migrate.Up)
	return err
}

func dsn(cfg PostgreSQLConfig, database, sslmode string) string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.Username, cfg.Password, database, sslmode)
}
