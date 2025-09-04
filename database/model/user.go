package model

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Name     string `json:"name" gorm:"not null;index;size:100"`
	Email    string `json:"email" gorm:"not null;unique;size:100"`
	Password string `json:"password" gorm:"not null;size:100"`
}
