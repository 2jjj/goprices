package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DiscordToken   string
	DatabasePath   string
	ScrapeInterval int
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println(".env nao encontrado, usando variaveis de ambiente do sistema")
	}

	return &Config{
		DiscordToken:   os.Getenv("DISCORD_TOKEN"),
		DatabasePath:   getEnvOrDefault("DB_PATH", "goprices.db"),
		ScrapeInterval: 30,
	}
}

func getEnvOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
