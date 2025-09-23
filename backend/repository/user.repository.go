package repository

import "github.com/Nina-99/SIGETSOP/backend/models"

type UserRepository interface {
	Create(user *models.User) error
	Update(user *models.User) error
	Delete(user *models.User) error
	FindById(userId uint) (*models.User, error)
	FindAll() ([]models.User, error)
	FindByUsername(username string) (*models.User, error)
}
