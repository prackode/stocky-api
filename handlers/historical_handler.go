package handlers

import (
	"net/http"

	"stocky/db"

	"github.com/gin-gonic/gin"
)

func HistoricalINRHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.Param("userId")

		data, err := db.GetHistoricalINR(db.DB, userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"history": data})
	}
}
