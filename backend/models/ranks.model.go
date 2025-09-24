package models

import "time"

type Ranks struct {
	Id           uint   `gorm:"primary_key" json:"id"`
	Rank         string `gorm:"unique;not null" json:"rank"`
	RankAbbr     string `gorm:"unique;not null" json:"rankabbr"`
	CreatedAt    time.Time
	UpdateAt     time.Time
	DeleteAt     time.Time
	UserIdCreate uint
	UserIdUpdate uint
	UserIdDelete uint
}
