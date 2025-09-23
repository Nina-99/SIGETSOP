package service

import (
	"github.com/Nina-99/SIGETSOP/backend/data/request"
	"github.com/Nina-99/SIGETSOP/backend/models"
	"github.com/Nina-99/SIGETSOP/backend/repository"
	"github.com/Nina-99/SIGETSOP/backend/utils"
	"github.com/go-playground/validator/v10"
	"golang.org/x/crypto/bcrypt"
)

type UserServiceImpl struct {
	UserRepository repository.UserRepository
	Validate       *validator.Validate
}

func NewUserServiceImpl(userRepository repository.UserRepository, validate *validator.Validate) UserService {
	return &UserServiceImpl{
		UserRepository: userRepository,
		Validate:       validate,
	}
}

// NOTE: Login implements UserService
func (u *UserServiceImpl) Login(req request.LoginUserRequest) (string, error) {
	// Find username in database
	user, err := u.UserRepository.FindByUsername(req.Username)
	match := utils.VerifyPassword(req.Password, user.Password)
	if err != nil || match == false {
		return "", err
	}
	return utils.GenerateJWT(user.Id, user.Username)
}

// NOTE: Register implements UserService
func (u *UserServiceImpl) Register(req request.RegisterUserRequest) (string, error) {
	hash, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	user := models.User{Username: req.Username, Email: req.Email, Password: string(hash)}
	if err := u.UserRepository.Create(&user); err != nil {
		return "", err
	}
	return utils.GenerateJWT(user.Id, user.Username)
}

// NOTE: Update implements UserServiceImpl
func (u *UserServiceImpl) Update(userId uint, req request.RegisterUserRequest) error {
	user, err := u.UserRepository.FindById(userId)
	if err != nil {
		return err
	}
	user.Username = req.Username
	user.Email = req.Email
	user.Password = req.Password
	return u.UserRepository.Update(user)
}

// NOTE: Delete user implements UserService
func (u *UserServiceImpl) Delete(userId uint) error {
	user, err := u.UserRepository.FindById(userId)
	if err != nil {
		return err
	}
	return u.UserRepository.Delete(user)
}

// NOTE: FindAll user implements UserService
func (a *UserServiceImpl) FindAll() ([]models.User, error) {
	return a.UserRepository.FindAll()
}

// NOTE: FindUsername user implements UserService
func (a *UserServiceImpl) FindUsername(Username string) (*models.User, error) {
	return a.UserRepository.FindByUsername(Username)
}
