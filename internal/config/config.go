package config

import (
	"fmt"
	"net/url"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port             string
	DatabaseURL      string
	DatabaseSchema   string
	DatabaseUser     string
	DatabasePassword string
	DatabaseHost     string
	DatabasePort     string
	DatabaseName     string
	JWTSecret        string
	CORSOrigin       string
	CookieSecure     bool
}

func LoadConfig() *Config {
	_ = godotenv.Load()

	dbSchema := getEnv("DATABASE_SCHEMA", "library")
	dbUser := getEnv("DB_USER", "")
	dbPassword := getEnv("DB_PASSWORD", "")
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbName := getEnv("DB_NAME", "library")

	dbURL := buildDatabaseURL(dbUser, dbPassword, dbHost, dbPort, dbName, dbSchema)

	return &Config{
		Port:             getEnv("PORT", "8080"),
		DatabaseURL:      dbURL,
		DatabaseSchema:   dbSchema,
		DatabaseUser:     dbUser,
		DatabasePassword: dbPassword,
		DatabaseHost:     dbHost,
		DatabasePort:     dbPort,
		DatabaseName:     dbName,
		JWTSecret:        getEnv("JWT_SECRET", "your-secret-key"),
		CORSOrigin:       getEnv("CORS_ORIGIN", "*"),
		CookieSecure:     getEnv("COOKIE_SECURE", "false") == "true",
	}
}

func buildDatabaseURL(user, password, host, port, dbName, schema string) string {
	var connStr string
	if user != "" && password != "" {
		connStr = fmt.Sprintf("postgres://%s:%s@%s:%s/%s", url.QueryEscape(user), url.QueryEscape(password), host, port, dbName)
	} else if user != "" {
		connStr = fmt.Sprintf("postgres://%s@%s:%s/%s", url.QueryEscape(user), host, port, dbName)
	} else {
		connStr = fmt.Sprintf("postgres://%s:%s/%s", host, port, dbName)
	}

	params := url.Values{}
	params.Set("search_path", schema)
	params.Set("sslmode", "disable")

	connStr += "?" + params.Encode()
	return connStr
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
