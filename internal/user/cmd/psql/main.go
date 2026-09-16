package main

import (
	"flag"
	"log"

	"simora/internal/user/config"
	"simora/internal/user/repository/psql"
	configloader "simora/pkg/config"
)

func main() {
	migrateUp := flag.Bool(
		"up",
		false,
		"Run pending migrations",
	)

	migrateDown := flag.Bool(
		"down",
		false,
		"Rollback last migration",
	)

	flag.Parse()

	if !*migrateUp && !*migrateDown {
		log.Fatal("use -up or -down")
	}

	if *migrateUp && *migrateDown {
		log.Fatal("use only one of -up or -down")
	}

	var cfg config.Config

	if err := configloader.Load(
		"env/user.yml",
		&cfg,
	); err != nil {
		log.Fatalf(
			"failed to load config: %v",
			err,
		)
	}

	db := psql.New(
		cfg.User.DB.PostgreSQL,
	)

	defer db.Conn().Close()

	switch {
	case *migrateUp:
		psql.MigrateUp(
			db.Conn(),
			cfg.User.DB.PostgreSQL,
		)

	case *migrateDown:
		psql.MigrateDown(
			db.Conn(),
			cfg.User.DB.PostgreSQL,
		)
	}
}
