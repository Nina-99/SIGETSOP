package models

import "time"

type User struct {
	Id        uint   `gorm:"primary_key" json:"id"`
	Username  string `gorm:"unique;not null" json:"username"`
	Email     string `gorm:"unique;not null" json:"email"`
	Password  string `gorm:"not null" json:"password"`
	RoleId    uint
	CreatedAt time.Time
	UpdateAt  time.Time
}
