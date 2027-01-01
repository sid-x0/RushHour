package config

import "os"

type Config struct {
	Port        string
	DatabaseURL string
	RedisAddr   string
	StreamName  string
	GroupName   string
}

func Load() *Config {
	return &Config{
		Port:        getEnv("PORT", "8080"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://postgres:password@localhost:5432/flashsale?sslmode=disable"),
		RedisAddr:   getEnv("REDIS_ADDR", "localhost:6379"),
		StreamName:  "orders:stream",
		GroupName:   "order_workers_group",
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
