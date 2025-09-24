package response

import "time"

type PersonnelResponse struct {
	Id                 uint      `json:"id"`
	FirstName          string    `json:"firstname" binding:"required"`
	MiddleName         string    `json:"middlename" binding:"required"`
	LastName           string    `json:"lastname" binding:"required"`
	MaternalName       string    `json:"maternalname" binding:"required"`
	IdentityCard       uint      `json:"identitycard"`
	Birthdate          time.Time `json:"birthdate"`
	Genre              string    `json:"genre"`
	Phone              int       `json:"phone"`
	JoiningPolice      time.Time `json:"joiningpolice"`
	YearsOld           time.Time `json:"yearsold"`
	Scale              string    `json:"scale"`
	InsuredNumber      string    `json:"insurednumber"`
	EmployerNumber     string    `json:"employernumber"`
	CompanyName        string    `json:"companyname"`
	CurrentDestination string    `json:"currentdestination"`
	Address            string    `json:"address"`
	DoorNumber         int       `json:"doornumber"`
	Area               string    `json:"area"`
	RankId             uint      `json:"rankid" binding:"required"`
}
