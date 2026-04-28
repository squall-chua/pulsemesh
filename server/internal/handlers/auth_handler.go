package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/squall-chua/go-rtc-mesh/server/internal/auth"
	"github.com/squall-chua/go-rtc-mesh/server/internal/config"
)

type AuthRequest struct {
	Username string `json:"username" binding:"required"`
}

func RegisterHandler(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req AuthRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		userID := uuid.New().String()
		token, err := auth.GenerateToken(userID, req.Username, cfg.JWTSecret)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"user_id":  userID,
			"username": req.Username,
			"token":    token,
		})
	}
}
