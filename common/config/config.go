package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

var Cfg Config

type Config struct {
	Environment environment
	Bot         botConfig
}

type environment string

const (
	Dev        environment = "dev"
	Production environment = "production"
)

var environmentMap = map[string]environment{
	"dev":        Dev,
	"production": Production,
}

type botConfig struct {
	BotToken    string
	BotUsername string
	DBUrl       string
}

func Init() {
	Cfg.Bot = botConfig{}

	Cfg.Environment = parseEnvironment()

	// gets env variables from .env in dev environment
	if Cfg.Environment == Dev {
		initFromEnvFile()
	}

	Cfg.Bot.BotToken = parseEnvString("BOT_TOKEN", "null")
	Cfg.Bot.BotUsername = parseEnvString("BOT_USERNAME", "null")

	pgUser := parseEnvString("POSTGRES_USER", "null")
	pgPassword := parseEnvString("POSTGRES_PASSWORD", "null")
	pgHost := parseEnvString("POSTGRES_HOST", "null")
	pgPort := parseEnvString("POSTGRES_PORT", "null")
	pgDB := parseEnvString("POSTGRES_DB", "null")

	Cfg.Bot.DBUrl = fmt.Sprintf("postgres://%s:%s@%s:%s/%s", pgUser, pgPassword, pgHost, pgPort, pgDB)
}

func initFromEnvFile() {
	envPath := os.Getenv("ENV_PATH")
	if envPath == "" {
		envPath = ".env"
	}

	err := godotenv.Load(envPath)
	if err != nil {
		log.Fatal("Error loading .env file")
	}
}

func parseEnvironment() environment {
	env, ok := environmentMap[os.Getenv("ENVIRONMENT")]
	if !ok {
		fmt.Println("ENVIRONMENT not set or invalid, using default value:", Dev)
		return Dev
	} else {
		return env
	}
}

func parseEnvInt(variable string, defaultValue int) int {
	value, err := strconv.Atoi(os.Getenv(variable))
	if err != nil {
		fmt.Println(variable, "not set or invalid, using default value:", defaultValue)
		return defaultValue
	} else {
		return value
	}
}

func parseEnvString(variable string, defaultValue string) string {
	value := os.Getenv(variable)
	if value == "" {
		fmt.Println(variable, "not set or invalid, using default value:", defaultValue)
		return defaultValue
	} else {
		return value
	}
}

func parseEnvStringArray(variable string, defaultValue []string) []string {
	arrayStr := os.Getenv(variable)
	if arrayStr == "" {
		fmt.Println(variable, "not set or invalid, using default value:", defaultValue)
		return defaultValue
	} else {
		array := strings.Split(arrayStr, ",")
		return array
	}
}
