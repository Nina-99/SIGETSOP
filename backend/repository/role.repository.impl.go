package repository

import (
	"github.com/Nina-99/SIGETSOP/backend/models"
	"gorm.io/gorm"
)

type RoleRepositoryImpl struct {
	db *gorm.DB
}

func NewRoleRepositoryImpl(db *gorm.DB) RoleRepository {
	return &RoleRepositoryImpl{db: db}
}

// NOTE: Function FindAll implements RoleRepository
func (r *RoleRepositoryImpl) FindAll() ([]models.Role, error) {
	var roles []models.Role
	err := r.db.Find(&roles).Error
	return roles, err
}

// NOTE: Function FindById implements RoleRepository
func (r *RoleRepositoryImpl) FindById(roleId uint) (*models.Role, error) {
	var role models.Role
	err := r.db.First(&role, roleId).Error
	return &role, err
}

// NOTE: Function Save implements RoleRepository
func (r *RoleRepositoryImpl) Create(role *models.Role) error {
	return r.db.Create(&role).Error
}

// NOTE: Function Update implements RoleRepository
func (r *RoleRepositoryImpl) Update(role *models.Role) error {
	return r.db.Save(role).Error
}

// NOTE: Function Delete implements RoleRepository
func (r *RoleRepositoryImpl) Delete(role *models.Role) error {
	return r.db.Delete(role).Error
}
