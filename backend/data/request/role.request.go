package request

type CreateRoleRequest struct {
	RoleName string `json:"rolename" binding:"required"`
}
