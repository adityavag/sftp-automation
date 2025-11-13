package utils

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

var (
	// SFTP Configuration
	SftpHost     string
	SftpPort     int
	SftpUser     string
	SftpPassword string
	SftpDir      string
	LocalDir     string

	// DB Configuration
	DbUser     string
	DbPassword string
	DbHost     string
	DbPort     string
	DbName     string
)

func init() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Printf("[WARN] Error loading .env file: %v. Using system environment variables.", err)
	}

	// Load SFTP configuration
	SftpHost = getEnv("SFTP_HOST", "115.114.132.53")
	SftpPort = getEnvAsInt("SFTP_PORT", 6898)
	SftpUser = getEnv("SFTP_USER", "wecreditsftp")
	SftpPassword = getEnv("SFTP_PASSWORD", "Jsha#@1h1sbUl@#@si")
	SftpDir = getEnv("SFTP_DIR", "/wecreditsftp/IN/")
	LocalDir = getEnv("LOCAL_DIR", "/Users/adityavardhanagarwal/Desktop/Task 1/testDir")

	// Load DB configuration
	DbUser = getEnv("DB_USER", "root")
	DbPassword = getEnv("DB_PASSWORD", "root")
	DbHost = getEnv("DB_HOST", "localhost")
	DbPort = getEnv("DB_PORT", "3306")
	DbName = getEnv("DB_NAME", "MARKETING")
}

// getEnv retrieves an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvAsInt retrieves an environment variable as integer or returns a default value
func getEnvAsInt(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		log.Printf("[WARN] Invalid integer value for %s: %s. Using default: %d", key, valueStr, defaultValue)
		return defaultValue
	}
	return value
}
