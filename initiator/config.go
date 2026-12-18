package initiator

import (
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL          string
	RedisAddress         string
	JWTSecret            string
	AccessTokenDuration  time.Duration
	RefreshTokenDuration time.Duration
}

func LoadConfig() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		return nil, fmt.Errorf("loading environment variables: %w", err)
	}

	cfg := &Config{
		DatabaseURL:  os.Getenv("DATABASE_URL"),
		RedisAddress: os.Getenv("REDIS_ADDRESS"),
		JWTSecret:    os.Getenv("JWT_SECRET"),
	}

	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	if cfg.RedisAddress == "" {
		return nil, fmt.Errorf("REDIS_ADDRESS is required")
	}

	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}

	accessDuration, err := time.ParseDuration(
		os.Getenv("ACCESS_TOKEN_DURATION"),
	)
	if err != nil || accessDuration <= 0 {
		return nil, fmt.Errorf("invalid ACCESS_TOKEN_DURATION")
	}

	refreshDuration, err := time.ParseDuration(
		os.Getenv("REFRESH_TOKEN_DURATION"),
	)
	if err != nil || refreshDuration <= 0 {
		return nil, fmt.Errorf("invalid REFRESH_TOKEN_DURATION")
	}

	cfg.AccessTokenDuration = accessDuration
	cfg.RefreshTokenDuration = refreshDuration

	return cfg, nil
}
