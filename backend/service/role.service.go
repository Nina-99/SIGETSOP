package service

import (
	"github.com/Nina-99/SIGETSOP/backend/data/request"
	"github.com/Nina-99/SIGETSOP/backend/models"
)

type RoleService interface {
	Create(req request.CreateRoleRequest) (string, error)
	Update(roleId uint, req request.CreateRoleRequest) error
	Delete(roleId uint) error
	FindAll() ([]models.Role, error)
}
