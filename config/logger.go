package config

import (
	"os"

	log "github.com/sirupsen/logrus"
)

func InitLogger() {
	log.SetOutput(os.Stdout)
	log.SetFormatter(&log.JSONFormatter{})

	if AppConfig.AppEnv == "local" {
		log.SetLevel(log.DebugLevel)
	} else {
		log.SetLevel(log.InfoLevel)
	}
}
