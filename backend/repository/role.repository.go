package repository

import "github.com/Nina-99/SIGETSOP/backend/models"

type RoleRepository interface {
	Create(role *models.Role) error
	Update(role *models.Role) error
	Delete(role *models.Role) error
	FindById(roleId uint) (*models.Role, error)
	FindAll() ([]models.Role, error)
}
