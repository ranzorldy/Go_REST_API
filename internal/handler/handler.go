package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"golang_rest/internal/model"
	"golang_rest/internal/repository"
)

func CreateStudent(c *gin.Context) {
	var student model.Student
	if err := c.ShouldBindJSON(&student); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	newStudent, err := repository.CreateStudent(student)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not create student"})
		return
	}

	c.JSON(http.StatusCreated, newStudent)
}

func GetStudents(c *gin.Context) {
	students, err := repository.GetStudents()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not fetch students"})
		return
	}
	c.JSON(http.StatusOK, students)
}

func GetStudentByID(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	student, err := repository.GetStudentByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Student not found"})
		return
	}
	c.JSON(http.StatusOK, student)
}
