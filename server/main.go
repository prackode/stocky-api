package main

import (
	"context"
	"net/http"

	"stocky/config"
	"stocky/db"
	"stocky/handlers"
	workers "stocky/price-worker"
	"stocky/services"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

func main() {
	config.Load()
	config.InitLogger()

	db.InitPostgres()

	log.Info("starting stocky api server")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// starting price worker in background
	workers.StartPriceWorker(ctx)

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

	router.GET("/today-stocks/:userId", handlers.TodayStocksHandler())
	router.GET("/historical-inr/:userId", handlers.HistoricalINRHandler())
	router.GET("/stats/:userId", handlers.StatsHandler())

	router.GET("/portfolio/:userId", handlers.PortfolioHandler())

	addr := ":" + config.AppConfig.AppPort
	if err := router.Run(addr); err != nil {
		log.WithError(err).Fatal("failed to start server")
	}
}
