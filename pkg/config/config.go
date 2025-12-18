package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	TelegramToken string
	MapboxToken   string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	telegramToken := os.Getenv("TELEGRAM_BOT_TOKEN")
	if telegramToken == "" {
		return nil, fmt.Errorf("TELEGRAM_BOT_TOKEN не встановлено")
	}

	mapboxToken := os.Getenv("MAPBOX_ACCESS_TOKEN")
	if mapboxToken == "" {
		return nil, fmt.Errorf("MAPBOX_ACCESS_TOKEN не встановлено")
	}

	return &Config{
		TelegramToken: telegramToken,
		MapboxToken:   mapboxToken,
	}, nil
}
