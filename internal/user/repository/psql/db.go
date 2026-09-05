package psql

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"
)

// TODO-> refactor-migrations and user db config like business service
type Config struct {
	Username string `koanf:"username"`
	Password string `koanf:"password"`
	Port     int    `koanf:"port"`
	Host     string `koanf:"host"`
	DBName   string `koanf:"db_name"`
	SSLMode  string `koanf:"sslmode"`
}

type PsqlDB struct {
	config Config
	db     *sql.DB
}

func (m *PsqlDB) Conn() *sql.DB {
	return m.db
}

func New(config Config) *PsqlDB {
	sslmode := config.SSLMode
	if sslmode == "" {
		sslmode = "disable"
	}
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		config.Host,
		config.Port,
		config.Username,
		config.Password,
		config.DBName,
		sslmode,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		panic(fmt.Errorf("can't open postgres db: %v", err))
	}

	if err := db.Ping(); err != nil {
		panic(fmt.Errorf("can't connect postgres db: %v", err))
	}

	db.SetConnMaxLifetime(time.Minute * 3)
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(10)

	return &PsqlDB{config: config, db: db}
}
