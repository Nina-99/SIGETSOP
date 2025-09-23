package service

import (
	"github.com/Nina-99/SIGETSOP/backend/data/request"
	"github.com/Nina-99/SIGETSOP/backend/models"
	"github.com/Nina-99/SIGETSOP/backend/repository"
	"github.com/go-playground/validator/v10"
)

type RoleServiceImpl struct {
	RoleRepository repository.RoleRepository
	Validate       *validator.Validate
}

func NewRoleServiceImpl(roleRepository repository.RoleRepository, validate *validator.Validate) RoleService {
	return &RoleServiceImpl{
		RoleRepository: roleRepository,
		Validate:       validate,
	}
}

// NOTE: Function Create implements RoleService
func (r *RoleServiceImpl) Create(req request.CreateRoleRequest) (string, error) {
	if err := r.Validate.Struct(req); err != nil {
		return "", err
	}
	role := models.Role{RoleName: req.RoleName}
	if err := r.RoleRepository.Create(&role); err != nil {
		return "", err
	}
	return "Create role Successfully", nil
}

// NOTE: Function Update implements RoleServiceImpl
func (r *RoleServiceImpl) Update(roleId uint, req request.CreateRoleRequest) error {
	role, err := r.RoleRepository.FindById(roleId)
	if err != nil {
		return err
	}
	role.RoleName = req.RoleName
	return r.RoleRepository.Update(role)
}

// NOTE: Function Delete implements RoleServiceImpl
func (r *RoleServiceImpl) Delete(roleId uint) error {
	role, err := r.RoleRepository.FindById(roleId)
	if err != nil {
		return err
	}
	return r.RoleRepository.Delete(role)
}

// NOTE: Function FindAll implements RoleServiceImpl
func (r *RoleServiceImpl) FindAll() ([]models.Role, error) {
	return r.RoleRepository.FindAll()
}
