package userrepo

import "gorm.io/gorm"

type UserModel struct {
	gorm.Model
	Username string `gorm:"size:100;uniqueIndex;not null"`
	Email    string `gorm:"size:255;uniqueIndex;not null"`
	Password string `gorm:"not null"`
}

func (*UserModel) TableName() string { return "users" }
