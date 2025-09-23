package main

import (
	"log"
	"unistay/config"
	"unistay/internal/api"
)

func main() {
	cfg, err := config.SetupEnv()

	if err != nil {
		log.Fatalf("config file is not loaded properly: %v", err) //Fatalf is like Printf but it calls os.Exit(1) after printing
	}

	api.StartServer(cfg)

}
