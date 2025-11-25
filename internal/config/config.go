package config

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort string
	DBUser  string
	DBPass  string
	DBHost  string
	DBPort  string
	DBName  string
	DBParams string
}

func Load() *Config {
	_ = godotenv.Load()

	cfg := &Config{
		AppPort:  getenv("APP_PORT", "8080"),
		DBUser:   getenv("DB_USER", "root"),
		DBPass:   getenv("DB_PASS", "root"),
		DBHost:   getenv("DB_HOST", "127.0.0.1"),
		DBPort:   getenv("DB_PORT", "8889"),
		DBName:   getenv("DB_NAME", "islamic_history"),
		DBParams: getenv("DB_PARAMS", "charset=utf8mb4&parseTime=True&loc=Local"),
	}

	return cfg
}

func getenv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

func (c *Config) DSN() string {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?%s",
		c.DBUser,
		c.DBPass,
		c.DBHost,
		c.DBPort,
		c.DBName,
		c.DBParams,
	)
	log.Printf("Database DSN: %s", dsn)
	return dsn
}