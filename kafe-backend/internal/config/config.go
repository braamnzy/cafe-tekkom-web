package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port       string
	DBDSN      string
	JWTSecret  string
	CORSOrigin string
}

func Load() *Config {
	_ = godotenv.Load()

	return &Config{
		Port:       getEnv("PORT", "3000"),
		DBDSN:      getEnv("DB_DSN", "user:pass@tcp(localhost:3306)/kafe?parseTime=true"),
		JWTSecret:  getEnv("JWT_SECRET", "ganti-random-panjang-minimal-32-karakter"),
		CORSOrigin: getEnv("CORS_ORIGIN", "http://localhost:5173"),
	}
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		return val
	}
	return fallback
}