package config

import (
	"os"
	"strconv"
)

type Config struct {
	Addr            string
	DBPath          string
	AdminToken      string
	CORSOrigin      string
	AWSRegion       string
	AWSAccountID    string
	SecretMaxSizeKB int
}

func Load() Config {
	return Config{
		Addr:            getEnv("EMULE_AWS_ADDR", ":4566"),
		DBPath:          getEnv("EMULE_AWS_DB_PATH", "./emule-aws.db"),
		AdminToken:      getEnv("EMULE_AWS_ADMIN_TOKEN", "local-dev-token"),
		CORSOrigin:      getEnv("EMULE_AWS_CORS_ORIGIN", "http://localhost:4321"),
		AWSRegion:       getEnv("EMULE_AWS_REGION", "us-east-1"),
		AWSAccountID:    getEnv("EMULE_AWS_ACCOUNT_ID", "000000000000"),
		SecretMaxSizeKB: getEnvInt("EMULE_AWS_SECRET_MAX_SIZE_KB", 64),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return fallback
	}
	return n
}
