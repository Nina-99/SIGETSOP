package request

type RegisterUserRequest struct {
	FirstName    string `json:"firstname" binding:"required"`
	MiddleName   string `json:"middlename" binding:"required"`
	LastName     string `json:"lastname" binding:"required"`
	MaternalName string `json:"maternalname" binding:"required"`
	Username     string `json:"username" binding:"required"`
	Email        string `json:"email" binding:"required,email"`
	Password     string `json:"password" binding:"required"`
	RoleId       uint   `json:"rolename" binding:"required"`
}

type LoginUserRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}
