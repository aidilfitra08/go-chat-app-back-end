package controllers

import (
	"net/http"

	"github.com/aidilfitra08/go-chat-back-end/models"
	"github.com/gin-gonic/gin"
)

func CreateMessage(c *gin.Context) {
	var input struct {
		Content string `json:"content" binding:"required"`
		RoomID  uint   `json:"room_id" binding:"required"`
		UserID  uint   `json:"user_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	msg := models.Message{
		Content: input.Content,
		RoomID:  input.RoomID,
		UserID:  input.UserID,
	}
	if err := models.DB.Create(&msg).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to create message"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Message sent", "data": msg})
}

func GetMessages(c *gin.Context) {
	roomID := c.Query("room_id")
	if roomID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "room_id is required"})
		return
	}
	var messages []models.Message
	if err := models.DB.Where("room_id = ?", roomID).Find(&messages).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve messages"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"messages": messages})
}
