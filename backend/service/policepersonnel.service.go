package service

import (
	"github.com/Nina-99/SIGETSOP/backend/data/request"
	"github.com/Nina-99/SIGETSOP/backend/models"
)

type PersonnelService interface {
	Register(req request.RegisterPersonnelRequest) (string, error)
	Update(personnelId uint, req request.RegisterPersonnelRequest) error
	Delete(personnelId uint) error
	FindAll() ([]models.PolicePersonnel, error)
	FindFirstName(FirstName string) (*models.PolicePersonnel, error)
	FindLastName(lastName string) (*models.PolicePersonnel, error)
	FindIdentityCard(IdentityCard uint) (*models.PolicePersonnel, error)
}
