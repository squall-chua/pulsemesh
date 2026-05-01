package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port      string
	JWTSecret string
	Env       string
	DBType    string
	DBDSN     string
}

func LoadConfig() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	return &Config{
		Port:      getEnv("PORT", "8080"),
		JWTSecret: getEnv("JWT_SECRET", "pulsemesh-secret-key-change-this"),
		Env:       getEnv("ENV", "development"),
		DBType:    getEnv("DB_TYPE", "memory"), // "memory" or "sqlite"
		DBDSN:     getEnv("DB_DSN", "pulsemesh.db"),
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
