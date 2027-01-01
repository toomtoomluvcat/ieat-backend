package config

import (
	"errors"
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL       string
	ClientID          string
	ClientSecret      string
	GoogleRedirectURL string
	SessionSecret     string
	FrontendURL       string
}

func Load() (Config, error) {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using environment variables only")
	}

	cfg := Config{
		DatabaseURL:       os.Getenv("DATABASE_URL"),
		ClientID:          os.Getenv("GOOGLE_CLIENT_ID"),
		ClientSecret:      os.Getenv("GOOGLE_CLIENT_SECRET"),
		GoogleRedirectURL: os.Getenv("GOOGLE_REDIRECT_URL"),
		SessionSecret:     os.Getenv("SESSION_SECRET"),
		FrontendURL:       os.Getenv("FRONTEND_URL"),
	}

	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	if cfg.ClientID == "" {
		return Config{}, errors.New("GOOGLE_CLIENT_ID is required")
	}
	if cfg.ClientSecret == "" {
		return Config{}, errors.New("GOOGLE_CLIENT_SECRET is required")
	}
	if cfg.GoogleRedirectURL == "" {
		return Config{}, errors.New("GOOGLE_REDIRECT_URL is required")
	}
	if len(cfg.SessionSecret) < 32 {
		return Config{}, errors.New("SESSION_SECRET is required (at least 32 characters)")
	}
	if cfg.FrontendURL == "" {
		cfg.FrontendURL = "http://localhost:3000"
	}
	return cfg, nil
}
