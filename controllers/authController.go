package controllers

import (
	"net/http"

	"jwt-auth-go/models"
	"jwt-auth-go/utils"

	"github.com/gin-gonic/gin"
)

var users = []models.User{
	{Username: "admin", Password: "password"},
}

func Login(c *gin.Context) {
	var input models.User

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	for _, u := range users {
		if u.Username == input.Username && u.Password == input.Password {
			token, _ := utils.GenerateToken(u.Username)
			c.JSON(http.StatusOK, gin.H{"token": token})
			return
		}
	}

	c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
}
