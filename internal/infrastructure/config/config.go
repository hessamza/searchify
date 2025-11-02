package config

import (
	"log"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

const ErrUnableToParseEnvValue = "unable to parse %s value %s"

func getInteger(env string) int {
	val := os.Getenv(env)
	if val == "" {
		return 0
	}
	if strings.Trim(val, " ") == "" {
		return 0
	}
	out, err := strconv.Atoi(val)
	if err != nil {
		log.Fatalf(ErrUnableToParseEnvValue, env, err)
	}
	return out
}

func getBool(env string) bool {
	val := os.Getenv(env)
	if val == "" {
		return false
	}
	if strings.Trim(val, " ") == "" {
		return false
	}
	out, err := strconv.ParseBool(val)
	if err != nil {
		log.Fatalf(ErrUnableToParseEnvValue, env, err)
	}
	return out
}

func getEnvWithDefault(env, defaultValue string) string {
	val := os.Getenv(env)
	if val == "" {
		return defaultValue
	}
	if strings.Trim(val, " ") == "" {
		return defaultValue
	}
	return val
}

// getEnvWithFallback tries to get the primary env var, falls back to secondary if primary is empty
func getEnvWithFallback(primary, fallback string) string {
	val := os.Getenv(primary)
	if val != "" && strings.Trim(val, " ") != "" {
		return val
	}
	return os.Getenv(fallback)
}

func Load() (*Config, error) {
	log.Println("Loading config")

	envPath := ".env"
	if os.Getenv(envPath) != "" {
		envPath = os.Getenv(envPath)
	} else if len(os.Args) > 1 {
		envPath = os.Args[1]
	}

	err := godotenv.Load(envPath)
	if err != nil {
		return nil, err
	}

	encodedPassword, _ := url.QueryUnescape(os.Getenv("DB_PASSWORD"))

	conf := Config{
		LogLevel: os.Getenv("LOG_LEVEL"),
		Driver:   os.Getenv("DB_DRIVER"),
		App: App{
			RunMigrations: getBool("APP_RUN_MIGRATIONS"),
		},
		PgDatabase: PgDatabase{
			Host:        os.Getenv("DB_HOST"),
			Port:        getInteger("DB_PORT"),
			User:        os.Getenv("DB_USER"),
			Password:    encodedPassword,
			Name:        os.Getenv("DB_NAME"),
			SSLMode:     os.Getenv("DB_SSL_MODE"),
			SSLRootCert: os.Getenv("SSL_ROOT_CERT"),
			SSLCert:     os.Getenv("SSL_CERT"),
			SSLKey:      os.Getenv("SSL_KEY"),
		},
		SearchEngine: SearchEngine{
			SearchType: getEnvWithDefault("SEARCH_TYPE", "elasticsearch"), // Default to elasticsearch
			// Support both new generic names (SEARCH_*) and old ELASTIC_* names for backward compatibility
			URL:        getEnvWithFallback("SEARCH_URL", "ELASTIC_URL"),
			User:       getEnvWithFallback("SEARCH_USER", "ELASTIC_USER"),
			Password:   getEnvWithFallback("SEARCH_PASSWORD", "ELASTIC_PASS"),
			ReadAlias:  getEnvWithFallback("SEARCH_READ_ALIAS", "ELASTIC_READ_ALIAS"),
			WriteAlias: getEnvWithFallback("SEARCH_WRITE_ALIAS", "ELASTIC_WRITE_ALIAS"),
		},
		SearchAlias: SearchAlias{
			WriteAlias: os.Getenv("WRITE_ALIAS"),
		},
		ClientRest: RestConfig{
			IP:   os.Getenv("CLIENT_REST_IP"),
			Port: uint(getInteger("CLIENT_REST_PORT")),
			CORS: os.Getenv("CLIENT_REST_CORS"),
			URL:  os.Getenv("CLIENT_REST_URL"),
			Mode: os.Getenv("CLIENT_REST_MODE"),
		},
	}

	return &conf, nil
}
