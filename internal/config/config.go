package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AuthToken string
	BaseURL   string
}

func Load() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, relying on system env")
	}

	return &Config{
		AuthToken: os.Getenv("auth_token"),
		BaseURL:   "https://library.ajou.ac.kr/smufu-api/api/mo/rooms-at-seat/",
	}
}
