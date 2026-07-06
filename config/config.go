package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	JWTSecret   string
	DatabaseURL string
	URLServer   string
}

func LoadConfig() *Config {
	err := godotenv.Load(".env")
	if err != nil {
		log.Println("No se encontró archivo .env")
	}

	appConfig := &Config{
		Port:        getEnv("PORT", ":5050"),
		JWTSecret:   getEnv("JWTSECRET", "mysecretkey"),
		DatabaseURL: getEnv("DATABASE_URL", "mysql://root:@tcp(localhost:3306)/dbname"),
		URLServer:   getEnv("URL_SERVER", "http://localhost"),
	}

	return appConfig
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
