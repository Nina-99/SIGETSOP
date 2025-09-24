package repository

import (
	"github.com/Nina-99/SIGETSOP/backend/models"
	"gorm.io/gorm"
)

type UserRepositoryImpl struct {
	db *gorm.DB
}

func NewUserRepositoryImpl(db *gorm.DB) UserRepository {
	return &UserRepositoryImpl{db: db}
}

// NOTE: FindAll implements UserRepository
func (u *UserRepositoryImpl) FindAll() ([]models.User, error) {
	var users []models.User
	err := u.db.Find(&users).Error
	return users, err
}

// NOTE: FindById implements UsersRepository
func (u *UserRepositoryImpl) FindById(userId uint) (*models.User, error) {
	var user models.User
	err := u.db.First(&user, userId).Error
	return &user, err
}

// NOTE: FindByUsername implements UsersRepository
func (u *UserRepositoryImpl) FindByUsername(username string) (*models.User, error) {
	var user models.User
	err := u.db.Where("username = ?", username).First(&user).Error
	return &user, err
}

// NOTE: Save implements UsersRepository
func (u *UserRepositoryImpl) Create(user *models.User) error {
	return u.db.Create(&user).Error
}

// NOTE: Update implements UsersRepository
func (u *UserRepositoryImpl) Update(user *models.User) error {
	return u.db.Save(user).Error
}

// NOTE: Delete implements UsersRepository
func (u *UserRepositoryImpl) Delete(user *models.User) error {
	return u.db.Delete(user).Error
}
