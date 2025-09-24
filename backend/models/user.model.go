package models

import "time"

type User struct {
	Id           uint   `gorm:"primary_key" json:"id"`
	FirstName    string `gorm:"not null" json:"firstname"`
	MiddleName   string `gorm:"not null" json:"middlename"`
	LastName     string `gorm:"not null" json:"lastname"`
	MaternalName string `gorm:"not null" json:"maternalname"`
	Username     string `gorm:"unique;not null" json:"username"`
	Email        string `gorm:"unique;not null" json:"email"`
	Password     string `gorm:"not null" json:"password"`
	RoleId       uint
	CreatedAt    time.Time
	UpdateAt     time.Time
	DeleteAt     time.Time
	UserIdCreate uint
	UserIdUpdate uint
	UserIdDelete uint
}
