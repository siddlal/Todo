package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabseURL         string
	GoogeleClientId    string
	GoogleClientSecret string
	GoogleRedirectURL  string
	JWTSecret          string
	FrontendURL        string
	Port               string
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	return &Config{
		DatabseURL:         getEnv("DATABASE_URL", ""),
		GoogeleClientId:    getEnv("Google_Client_Id", ""),
		GoogleClientSecret: getEnv("Google_client_Secret", ""),
		GoogleRedirectURL:  getEnv("Google_Redirect_URL", "http://localhost:8080/api/auth/google/callback"),
		JWTSecret:          getEnv("JWT_Secret", "your-secret-key"),
		FrontendURL:        getEnv("FRONTEND_URL", "http://localhost:3000"),
		Port:               getEnv("PORT", "8080"),
	}
}

func getEnv(key, fallback string) string{
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
