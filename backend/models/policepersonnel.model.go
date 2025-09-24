package models

import "time"

type PolicePersonnel struct {
	Id                 uint      `gorm:"primary_key" json:"id"`
	FirstName          string    `gorm:"not null" json:"firstname"`
	MiddleName         string    `gorm:"not null" json:"middlename"`
	LastName           string    `gorm:"not null" json:"lastname"`
	MaternalName       string    `gorm:"not null" json:"maternalname"`
	IdentityCard       uint      `gorm:"not null" json:"identitycard"`
	Birthdate          time.Time `gorm:"not null" json:"birthdate"`
	Genre              string    `gorm:"not null" json:"genre"`
	Phone              int       `gorm:"not null" json:"phone"`
	JoiningPolice      time.Time `gorm:"not null" json:"joiningpolice"`
	YearsOld           time.Time `gorm:"not null" json:"yearsold"`
	Scale              string    `gorm:"not null" json:"scale"`
	InsuredNumber      string    `gorm:"not null" json:"insurednumber"`
	EmployerNumber     string    `gorm:"not null" json:"employernumber"`
	CompanyName        string    `gorm:"not null" json:"companyname"`
	CurrentDestination string    `gorm:"not null" json:"currentdestination"`
	Address            string    `gorm:"not null" json:"address"`
	DoorNumber         int       `json:"doornumber"`
	Area               string    `json:"area"`
	RankId             uint
	CreatedAt          time.Time
	UpdateAt           time.Time
	DeleteAt           time.Time
	UserIdCreate       uint
	UserIdUpdate       uint
	UserIdDelete       uint
}
