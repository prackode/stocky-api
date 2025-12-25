package handlers

import (
	"net/http"

	"stocky/services"

	"github.com/gin-gonic/gin"
)

type RewardRequest struct {
	UserID      string  `json:"user_id" binding:"required"`
	StockSymbol string  `json:"stock_symbol" binding:"required"`
	Quantity    float64 `json:"quantity" binding:"required,gt=0"`
}

func RewardHandler(svc *services.RewardService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req RewardRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		key := c.GetHeader("Idempotency-Key")
		var idempotencyKey *string
		if key != "" {
			idempotencyKey = &key
		}

		if err := svc.RewardUser(
			c.Request.Context(),
			req.UserID,
			req.StockSymbol,
			req.Quantity,
			idempotencyKey,
		); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"status": "rewarded"})
	}
}
