package models

type Role struct {
	Id       uint   `gorm:"primary_key" json:"id"`
	RoleName string `gorm:"unique;not null" json:"rolename"`
}
