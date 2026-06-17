package router

import (
	"github.com/IamUnusual/golang-chat/database"
	"github.com/IamUnusual/golang-chat/handlers"
	"github.com/IamUnusual/golang-chat/middleware"
	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	db := database.GetDB()

	// Initialize handlers
	userHandler := handlers.NewUserHandler(db)
	chatHandler := handlers.NewChatHandler(db)
	messageHandler := handlers.NewMessageHandler(db)

	// Public routes
	r.POST("/api/auth/register", userHandler.Register)
	r.POST("/api/auth/login", userHandler.Login)

	// Protected routes
	protected := r.Group("")
	protected.Use(middleware.AuthMiddleware())
	{
		// User routes
		protected.GET("/api/users/profile", userHandler.GetProfile)

		// Conversation routes
		protected.POST("/api/conversations", chatHandler.CreateConversation)
		protected.GET("/api/conversations", chatHandler.GetConversations)
		protected.GET("/api/conversations/:conversation_id", chatHandler.GetConversation)
		protected.DELETE("/api/conversations/:conversation_id", chatHandler.DeleteConversation)

		// Message routes
		protected.POST("/api/messages", messageHandler.SendMessage)
		protected.GET("/api/messages/conversation/:conversation_id", messageHandler.GetMessages)
	}

	return r
}
