package main

import (
	"flag"
	"log"

	"simora/internal/business/adapter/psql"
	"simora/internal/business/config"
	configloader "simora/pkg/config"
)

func main() {
	migrateUp := flag.Bool("up", false, "Run pending migrations")
	migrateDown := flag.Bool("down", false, "Rollback last migration")

	flag.Parse()

	if !*migrateUp && !*migrateDown {
		log.Fatal("use -up \nor\n  -down")
	}

	var cfg config.Config

	if err := configloader.Load("env/business.yml", &cfg); err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	switch {
	case *migrateUp:
		psql.MigrateUp(cfg.Business.DB.PostgreSQL)

	case *migrateDown:
		psql.MigrateDown(cfg.Business.DB.PostgreSQL)
	}
}
