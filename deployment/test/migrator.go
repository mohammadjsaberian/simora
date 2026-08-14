//go:build ignore

// Deprecated: use deployment/cmd/migrate instead.
package main

import (
	"simora/internal/user/repository/psql"
	"fmt"
)

func main() {
	cfg := psql.Config{
		Username: "postgres",
		Password: "postgres",
		Host:     "localhost",
		Port:     5456,
		DBName:   "simora_user_db",
	}

	m := psql.NewMigrator(cfg)

	fmt.Println("Running UP migrations...")
	m.Up()

	fmt.Println("Done")
}
