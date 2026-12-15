package config

import (
	"errors"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

/* --------------------------------- Helper --------------------------------- */
func get(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getDuration(key, def string) time.Duration {
	d, err := time.ParseDuration(get(key, def))
	if err != nil {
		d, _ = time.ParseDuration(def)
	}
	return d
}

func getList(key string) []string {
	var out []string
	for _, p := range strings.Split(os.Getenv(key), ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func validOrigin(o string) bool {
	u, err := url.Parse(o)
	return err == nil &&
		(u.Scheme == "http" || u.Scheme == "https") &&
		u.Host != "" && u.Path == "" && u.RawQuery == "" && u.Fragment == ""
}

/* -------------------------------------------------------------------------- */

type Config struct {
	Port               string
	DB                 DB
	JWTSecret          string
	JWTTTL             time.Duration
	CORSAllowedOrigins []string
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
		JWTSecret:          get("JWT_SECRET", "test"),
		JWTTTL:             getDuration("JWT_TTL", "60m"),
		CORSAllowedOrigins: getList("CORS_ALLOWED_ORIGINS"),
	}
}

func (c *Config) Validate() error {
	if len(c.JWTSecret) < 32 {
		return errors.New("JWT_SECRET must be at least 32 characters")
	}
	if c.JWTTTL <= 0 {
		return errors.New("JWT_TTL must be positive")
	}
	for _, o := range c.CORSAllowedOrigins {
		if !validOrigin(o) {
			return errors.New("CORS_ALLOWED_ORIGINS invalid")
		}
	}
	return nil
}
