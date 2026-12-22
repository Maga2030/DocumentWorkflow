package config

import (
	"errors"
	"os"
	"strconv"
	"time"
)

type Config struct {
	DatabaseURL string
	JWTSecret   string
	JWTTTL      time.Duration
	Port        string
}

// Load читает настройки из переменных окружения; секретов в коде нет.
func Load() (Config, error) {
	c := Config{
		DatabaseURL: os.Getenv("DATABASE_URL"),
		JWTSecret:   os.Getenv("JWT_SECRET"),
		JWTTTL:      time.Hour,
		Port:        os.Getenv("PORT"),
	}
	if c.DatabaseURL == "" {
		return c, errors.New("DATABASE_URL не задан")
	}
	if len(c.JWTSecret) < 32 {
		return c, errors.New("JWT_SECRET должен быть не короче 32 символов")
	}
	if v, err := strconv.Atoi(os.Getenv("JWT_TTL_SECONDS")); err == nil && v > 0 {
		c.JWTTTL = time.Duration(v) * time.Second
	}
	if c.Port == "" {
		c.Port = "8080"
	}
	return c, nil
}
