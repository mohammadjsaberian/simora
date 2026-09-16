package main

import (
	"log"
	_ "simora/internal/panel/docs"

	"simora/internal/panel/bootstrap"
)

// @title Simora Panel API
// @version 1.0
// @description Simora Panel API
// @BasePath /
//
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {

	app, err := bootstrap.New()
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Panel started")

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
