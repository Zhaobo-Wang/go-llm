package routes

import (
	"github.com/Zhaobo-Wang/go-project-unregister/controllers"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * 3600, // 12 hours
	}))

	api := r.Group("/api")

	api.POST("/register", controllers.Register)
	api.POST("/login", controllers.Login)

	api.GET("/todos", controllers.GetTodos)
	api.POST("/todos", controllers.CreateTodo)
	api.GET("/todos/:id", controllers.GetTodo)
	api.PATCH("/todos/:id", controllers.UpdateTodo)
	api.PUT("/todos/:id", controllers.UpdateTodo)
	api.DELETE("/todos/:id", controllers.DeleteTodo)

	// Todo file upload routes
	api.POST("/todos/:id/files", controllers.UploadTodoFile)
	api.GET("/todos/:id/files", controllers.GetTodoFiles)
	api.GET("/todos/files/:fileId/content", controllers.GetTodoFileContent)
	api.DELETE("/todos/files/:fileId", controllers.DeleteTodoFile)

	api.GET("/user-profile", controllers.GetUser)

	// New routes for message handling
	api.POST("/send-message", controllers.SendMessage)

	// Conversation routes
	api.GET("/conversations", controllers.GetConversations)
	api.POST("/conversations", controllers.CreateConversation)
	api.GET("/conversations/:id", controllers.GetConversation)
	api.DELETE("/conversations/:id", controllers.DeleteConversation)
	api.PUT("/conversations/:id/title", controllers.UpdateConversationTitle)

	// File upload routes
	api.POST("/files/upload", controllers.UploadFile)
	api.GET("/files/conversation/:conversation_id", controllers.GetFiles)
	api.GET("/files/:id/content", controllers.GetFileContent)
	api.DELETE("/files/:id", controllers.DeleteFile)

	return r
}
