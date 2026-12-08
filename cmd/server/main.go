package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"task-management-api/internal/handler"
	"task-management-api/internal/repository"
	"task-management-api/internal/service"
)

func main() {
	// Initialize each layer and inject its dependency from the layer below it.
	taskRepository := &repository.MemoryTaskRepository{}
	taskService := service.NewTaskService(taskRepository)
	taskHandler := handler.NewTaskHandler(taskService)

	// Create a Gin router with request logging and panic recovery middleware.
	router := gin.Default()

	// Keep the health check available for monitoring the running server.
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Server is running",
		})
	})

	// Group task endpoints under the current API version.
	apiV1 := router.Group("/api/v1")
	{
		apiV1.POST("/tasks", taskHandler.CreateTask)
		apiV1.GET("/tasks", taskHandler.GetAllTasks)
		apiV1.GET("/tasks/:id", taskHandler.GetTaskByID)
		apiV1.PUT("/tasks/:id", taskHandler.UpdateTask)
		apiV1.DELETE("/tasks/:id", taskHandler.DeleteTask)
	}

	// Start the HTTP server on port 8080 and report startup failures.
	if err := router.Run(":8080"); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
