package controllers

import (
	"net/http"
	"time"

	"github.com/aidilfitra08/go-chat-back-end/models"
	"github.com/gin-gonic/gin"
)

func CreateChatRoom(c *gin.Context) {
	var input struct {
		Name    string `json:"name" binding:"required"`
		Private bool   `json:"private"`
		OwnerID uint   `json:"owner_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	room := models.Room{
		Name:       input.Name,
		Private:    input.Private,
		LastActive: time.Now().Unix(),
		OwnerID:    input.OwnerID,
	}
	if err := models.DB.Create(&room).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Room already exists or invalid data"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Room created", "room": room})
}

func GetChatRooms(c *gin.Context) {
	ownerIDStr := c.Query("owner_id")
    if ownerIDStr == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "owner_id is required"})
        return
    }
	var rooms []models.Room
	if err := models.DB.Where("owner_id = ?", ownerIDStr).Find(&rooms).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve rooms"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"rooms": rooms})
}
