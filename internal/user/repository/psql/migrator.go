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
		dbConfig: cfg,
		dialect:  "postgres",
		migrations: &migrate.FileMigrationSource{
			Dir: "./internal/user/repository/psql/migrations"},
	}
}

func MigrateUp(db *sql.DB, cfg Config) {
	m := NewMigrator(cfg)
	m.Up()
	fmt.Println("Running up migrations...")
}
func MigrateDown(db *sql.DB, cfg Config) {
	m := NewMigrator(cfg)
	m.Down()
	fmt.Println("Running down migrations...")
}

func (m Migrator) db() *sql.DB {
	dsn := fmt.Sprintf(
		"postgresql://%s:%s@%s:%d/%s?sslmode=disable",
		m.dbConfig.Username,
		m.dbConfig.Password,
		m.dbConfig.Host,
		m.dbConfig.Port,
		m.dbConfig.DBName,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		panic(err)
	}

	return db
}

func (m Migrator) Up() {
	db := m.db()
	defer db.Close()

	n, err := migrate.Exec(db, m.dialect, m.migrations, migrate.Up)
	if err != nil {
		panic(fmt.Errorf("migration up failed: %v", err))
	}

	fmt.Printf("Applied %d migrations\n", n)
}

func (m Migrator) Down() {
	db := m.db()
	defer db.Close()

	n, err := migrate.Exec(db, m.dialect, m.migrations, migrate.Down)
	if err != nil {
		panic(fmt.Errorf("migration down failed: %v", err))
	}

	fmt.Printf("Reverted %d migrations\n", n)
}
