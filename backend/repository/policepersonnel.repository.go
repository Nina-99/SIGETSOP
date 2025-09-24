package repository

import "github.com/Nina-99/SIGETSOP/backend/models"

type PersonnelRepository interface {
	Create(personnel *models.PolicePersonnel) error
	Update(personnel *models.PolicePersonnel) error
	Delete(personnel *models.PolicePersonnel) error
	FindById(personnelId uint) (*models.PolicePersonnel, error)
	FindAll() ([]models.PolicePersonnel, error)
	FindByFirstName(firstname string) (*models.PolicePersonnel, error)
	FindByLastName(lastname string) (*models.PolicePersonnel, error)
	FindByIdentityCard(identitycard uint) (*models.PolicePersonnel, error)
}
