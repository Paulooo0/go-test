package config

import (
	"log"
	"log/slog"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

func Load(logger *slog.Logger) *Config {
	err := godotenv.Load(".env")
	if err != nil {
		logger.Warn("could not load .env file, using environment variables", "error", err)
	}

	var config Config

	// Server configuration
	config.Server.Port = getEnv("SERVER_PORT", ":8080")
	config.Server.HTTPTimeout = getEnvInt("HTTP_TIMEOUT", 10)
	config.Server.MaxIdleConns = getEnvInt("MAX_IDLE_CONNS", 100)
	config.Server.MaxOpenConns = getEnvInt("MAX_OPEN_CONNS", 100)

	// Backend configuration
	config.Backend.APIURL = getEnv("BACKEND_API_URL", "http://localhost:5007")
	config.Backend.Username = getEnv("BACKEND_USERNAME", "admin@school-admin.com")
	config.Backend.Password = getEnv("BACKEND_PASSWORD", "3OU4zn3q6Zh9")

	return &config
}

func getEnv(key string, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	log.Println("Environment variable " + key + " not found, using fallback value: " + fallback)
	return fallback
}

func getEnvInt(key string, fallback int) int {
	val := os.Getenv(key)
	if val == "" {
		log.Printf("Environment variable %s not found, using fallback value: %d\n", key, fallback)
		return fallback
	}
	intVal, err := strconv.Atoi(val)
	if err != nil {
		log.Printf("Invalid value for %s: %v, using fallback value: %d\n", key, err, fallback)
		return fallback
	}
	return intVal
}
