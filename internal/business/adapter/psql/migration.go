package psql

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
	migrate "github.com/rubenv/sql-migrate"
)

type Migrator struct {
	dialect    string
	dbConfig   Config
	migrations *migrate.FileMigrationSource
}

func NewMigrator(cfg Config) Migrator {
	return Migrator{
		dialect:  "postgres",
		dbConfig: cfg,
		migrations: &migrate.FileMigrationSource{
			Dir: "./internal/business/repository/psql/migrations",
		},
	}
}

func MigrateUp(cfg Config) {
	m := NewMigrator(cfg)
	m.Up()
}

func MigrateDown(cfg Config) {
	m := NewMigrator(cfg)
	m.Down()
}

func (m Migrator) db() *sql.DB {
	dsn := fmt.Sprintf(
		"postgresql://%s:%s@%s:%d/%s?sslmode=%s",
		m.dbConfig.Username,
		m.dbConfig.Password,
		m.dbConfig.Host,
		m.dbConfig.Port,
		m.dbConfig.DBName,
		m.dbConfig.SSLMode,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		panic(fmt.Errorf("can't open postgres db: %w", err))
	}

	if err := db.Ping(); err != nil {
		db.Close()
		panic(fmt.Errorf("can't connect to postgres db: %w", err))
	}

	return db
}

func (m Migrator) Up() {
	db := m.db()
	defer db.Close()

	n, err := migrate.Exec(
		db,
		m.dialect,
		m.migrations,
		migrate.Up,
	)
	if err != nil {
		panic(fmt.Errorf("migration up failed: %w", err))
	}

	fmt.Printf("Applied %d migrations\n", n)
}

func (m Migrator) Down() {
	db := m.db()
	defer db.Close()

	n, err := migrate.Exec(
		db,
		m.dialect,
		m.migrations,
		migrate.Down,
	)
	if err != nil {
		panic(fmt.Errorf("migration down failed: %w", err))
	}

	fmt.Printf("Reverted %d migrations\n", n)
}
