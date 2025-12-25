package main

import (
	"net/http"

	"stocky/config"
	"stocky/db"
	"stocky/handlers"
	"stocky/services"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

func main() {
	config.Load()
	config.InitLogger()

	db.InitPostgres()

	log.Info("starting stocky api server")

	router := gin.New()
	router.Use(gin.Recovery())

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"env":    config.AppConfig.AppEnv,
		})
	})

	rewardService := &services.RewardService{}
	router.POST("/reward", handlers.RewardHandler(rewardService))

	addr := ":" + config.AppConfig.AppPort
	if err := router.Run(addr); err != nil {
		log.WithError(err).Fatal("failed to start server")
	}
}
