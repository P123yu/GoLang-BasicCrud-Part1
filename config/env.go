package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

func LoadEnv() {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, using system env")
	}
}

func IsDev() bool {
	return os.Getenv("APP_ENV") == "dev"
}

func IsProd() bool {
	return os.Getenv("APP_ENV") == "prod"
}
