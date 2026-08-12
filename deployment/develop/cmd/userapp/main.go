package main

import (
	"simora/internal/user/config"
	"simora/internal/user/delivery/httpserver"
)

func main() {

	cfg := config.Load("config.yml")

	app := buildApplication(cfg)

	server := httpserver.New(
		cfg,
		app.TenantService,
		app.TenantValidator,
	)

	server.Serve()
}
