package main

import (
	"log"

	"github.com/joho/godotenv"
	"github.com/stark-AI-ML/borg/borg"
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env")
	}

	borg.Run()
}
