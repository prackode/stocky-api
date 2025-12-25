package config

import (
	"os"

	"github.com/joho/godotenv"
	log "github.com/sirupsen/logrus"
)

type Config struct {
	AppEnv  string
	AppPort string
}

var AppConfig *Config

func Load() {
	_ = godotenv.Load()

	cfg := &Config{
		AppEnv:  getVar("APP_ENV"),
		AppPort: getVar("APP_PORT"),
	}

	AppConfig = cfg

	log.WithField("env", cfg.AppEnv).Info("configuration loaded")
}

func getVar(key string) string {
	val := os.Getenv(key)
	if val == "" {
		log.Fatalf("missing required env var: %s", key)
	}
	return val
}
