package main

import (
	"fmt"
	"log"
	"simora/internal/user/config"
	configloader "simora/pkg/config"
)

func main() {
	var cfg config.Config

	if err := configloader.Load("env/business.yml", &cfg); err != nil {
		log.Fatal(err)
	}
	fmt.Println(cfg)
	fmt.Println("Hello business service")
}
