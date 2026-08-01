package controllers

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

type PinRequest struct {
	Pin string `json:"pin" binding:"required"`
}

func VerifyPin(c *gin.Context) {
	var req PinRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	expectedPin := os.Getenv("APP_PIN")
	if expectedPin == "" {
		expectedPin = "1234" // fallback
	}

	if req.Pin == expectedPin {
		c.JSON(http.StatusOK, gin.H{"message": "Success", "success": true})
	} else {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid PIN", "success": false})
	}
}
