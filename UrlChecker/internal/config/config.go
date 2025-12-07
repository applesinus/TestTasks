package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

var (
	NEW_CHAN_BUFFER_SIZE  int
	DONE_CHAN_BUFFER_SIZE int

	TIMEOUT time.Duration

	STATUS_UP          string
	STATUS_DOWN        string
	STATUS_NOT_CHECKED string

	DB_PREFFIX string
	DB_SUFFIX  string
)

func init() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using default values")
	}

	NEW_CHAN_BUFFER_SIZE = getEnvInt("NEW_CHAN_BUFFER_SIZE", 10)
	DONE_CHAN_BUFFER_SIZE = getEnvInt("DONE_CHAN_BUFFER_SIZE", 10)

	TIMEOUT = time.Duration(getEnvInt("TIMEOUT", 3)) * time.Second

	STATUS_UP = getEnv("STATUS_UP", "is avaliable")
	STATUS_DOWN = getEnv("STATUS_DOWN", "is not avaliable")
	STATUS_NOT_CHECKED = getEnv("STATUS_NOT_CHECKED", "not checked")

	DB_PREFFIX = fmt.Sprintf("%s/%s", strings.TrimSuffix(getEnv("DB_FOLDER", "data"), "/"), getEnv("DB_PREFFIX", "db_"))
	DB_SUFFIX = fmt.Sprintf("%s.%s", getEnv("DB_SUFFIX", ""), strings.TrimPrefix(getEnv("DB_EXTENSION", "json"), "."))
}

func getEnv(key, defaultValue string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	strValue, ok := os.LookupEnv(key)
	if !ok {
		return defaultValue
	}

	value, err := strconv.Atoi(strValue)
	if err != nil {
		log.Printf("Warning: could not parse env var %s. Using default value %d.", key, defaultValue)
		return defaultValue
	}
	return value
}
