package main

import (
	"golang_rest/internal/config"
	"golang_rest/internal/handler"
	"golang_rest/internal/model"

	"github.com/gin-gonic/gin"
)

func main() {
	// Connect DB
	config.ConnectDB()

	// Auto-migrate Student table
	config.DB.AutoMigrate(&model.Student{})

	// Setup router
	r := gin.Default()

	// Routes
	r.POST("/students", handler.CreateStudent)
	r.GET("/students", handler.GetStudents)
	r.GET("/students/:id", handler.GetStudentByID)

	// Run server
	r.Run(":8080")
}
