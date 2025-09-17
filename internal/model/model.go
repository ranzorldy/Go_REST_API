package model

type Student struct {
	ID uint `json:"id" gorm:"primaryKey;autoIncrement"`
	RegNo string `json:"reg_no"`
	Name string `json:"name"`
	Course string `json:"course"`
} 