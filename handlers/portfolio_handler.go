package handlers

import (
	"net/http"

	"stocky/db"

	"github.com/gin-gonic/gin"
)

func PortfolioHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.Param("userId")

		data, err := db.GetPortfolio(db.DB, userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		var total float64
		for _, h := range data {
			total += h.Quantity * h.Price
		}

		c.JSON(http.StatusOK, gin.H{
			"holdings": data,
			"value":    total,
		})
	}
}
