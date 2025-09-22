package main

import (
	"log"
	"os"
	"quiz-app/app"
	"quiz-app/initconfig/config"
)

func main() {
	if err := config.Load(); err != nil {
		log.Println("failed to load configurations: ", err)
		os.Exit(1)
	}

	svc, err := app.NewService()
	if err != nil {
		log.Println("failed to start login-service [POLARIS]: ", err)
		os.Exit(1)
	}

	svc.Run()
}
