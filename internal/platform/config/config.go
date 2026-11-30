package config

import (
	"os"

	"github.com/joho/godotenv"
)

/* --------------------------------- Helper --------------------------------- */
func get(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

/* -------------------------------------------------------------------------- */

type Config struct {
	Port string
	DB   DB
}

type DB struct {
	Host, Port, User, Password, Name, SSLMode string
}

func Load() *Config {
	_ = godotenv.Load()

	return &Config{
		Port: get("APP_PORT", "8080"),
		DB: DB{
			Host:     get("DB_HOST", "localhost"),
			Port:     get("DB_PORT", "5432"),
			User:     get("DB_USER", "postgres"),
			Password: get("DB_PASSWORD", "postgres"),
			Name:     get("DB_NAME", "myapp"),
			SSLMode:  get("DB_SSLMODE", "disable"),
		},
	}
}
