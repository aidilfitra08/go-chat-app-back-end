package routes

import (
	"github.com/aidilfitra08/go-chat-back-end/controllers"
	"github.com/gin-gonic/gin"
)

func ChatRoomRoutes(r gin.IRouter) {
	chat := r.Group("/rooms")
	chat.POST("/", controllers.CreateChatRoom)
	chat.GET("/", controllers.GetChatRooms)
}

func MessageRoutes(r gin.IRouter) {
	msg := r.Group("/messages")
	msg.POST("/", controllers.CreateMessage)
	msg.GET("/", controllers.GetMessages)
}

func WebSocketRoutes(r gin.IRouter) {
	r.GET("/ws/:roomId", controllers.WebSocketHandler)
}