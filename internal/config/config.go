package config

import (
	"fmt"
	"net/url"
	"os"
	"strings"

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
	PublicDir        string
}

func LoadConfig() *Config {
	_ = godotenv.Load()

	dbSchema := getEnv("DATABASE_SCHEMA", "library")

	// Check if DATABASE_URL is provided (e.g., from Heroku)
	dbURL := getEnv("DATABASE_URL", "")
	if dbURL != "" {
		dbURL = enhanceDatabaseURL(dbURL, dbSchema)
		dbUser, dbPassword, dbHost, dbPort, dbName := parseDatabaseURL(dbURL)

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
			PublicDir:        getEnv("PUBLIC_DIR", "public"),
		}
	}

	// Fallback to individual environment variables
	dbUser := getEnv("DB_USER", "")
	dbPassword := getEnv("DB_PASSWORD", "")
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbName := getEnv("DB_NAME", "library")

	dbURL = buildDatabaseURL(dbUser, dbPassword, dbHost, dbPort, dbName, dbSchema)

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
		PublicDir:        getEnv("PUBLIC_DIR", "public"),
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

func enhanceDatabaseURL(dbURL, schema string) string {
	parsedURL, err := url.Parse(dbURL)
	if err != nil {
		// If parsing fails, return original URL
		return dbURL
	}

	// Add or update search_path parameter
	params := parsedURL.Query()
	params.Set("search_path", schema)

	// Set sslmode if not already specified
	if params.Get("sslmode") == "" {
		params.Set("sslmode", "require")
	}

	parsedURL.RawQuery = params.Encode()
	return parsedURL.String()
}

func parseDatabaseURL(dbURL string) (user, password, host, port, dbName string) {
	parsedURL, err := url.Parse(dbURL)
	if err != nil {
		return "", "", "", "", ""
	}

	user = parsedURL.User.Username()
	password, _ = parsedURL.User.Password()
	host = parsedURL.Hostname()
	port = parsedURL.Port()
	if port == "" {
		port = "5432" // Default PostgreSQL port
	}
	dbName = strings.TrimPrefix(parsedURL.Path, "/")

	return user, password, host, port, dbName
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
