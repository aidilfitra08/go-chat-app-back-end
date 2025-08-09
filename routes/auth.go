package routes

import (
	"github.com/aidilfitra08/go-chat-back-end/controllers"
	"github.com/gin-gonic/gin"
)

func AuthRoutes(r gin.IRouter) {
	authGroup := r.Group("/auth")
	{
		authGroup.POST("/register", controllers.Register)
		authGroup.POST("/login", controllers.Login)
	}
}