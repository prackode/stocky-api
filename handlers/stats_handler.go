package handlers

import (
	"net/http"

	"stocky/db"

	"github.com/gin-gonic/gin"
)

func StatsHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.Param("userId")

		today, err := db.GetTodayRewards(db.DB, userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		portfolio, err := db.GetPortfolio(db.DB, userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		var total float64
		for _, h := range portfolio {
			total += h.Quantity * h.Price
		}

		c.JSON(http.StatusOK, gin.H{
			"today_rewards": today,
			"portfolio_inr": total,
		})
	}
}
