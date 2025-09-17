package repository

import (
	"golang_rest/internal/config"
	"golang_rest/internal/model"
)

func CreateStudent(student model.Student) (model.Student, error) {
	if err := config.DB.Create(&student).Error; err != nil {
		return student, err
	}
	return student, nil
}

func GetStudents() ([]model.Student, error) {
	var students []model.Student
	if err := config.DB.Find(&students).Error; err != nil {
		return nil, err
	}
	return students, nil
}

func GetStudentByID(id int) (model.Student, error) {
	var student model.Student
	if err := config.DB.First(&student, id).Error; err != nil {
		return student, err
	}
	return student, nil
}
