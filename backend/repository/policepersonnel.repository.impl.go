package repository

import (
	"github.com/Nina-99/SIGETSOP/backend/models"
	"gorm.io/gorm"
)

type PersonnelRepositoryImpl struct {
	db *gorm.DB
}

func NewPersonnelRepositoryImpl(db *gorm.DB) PersonnelRepository {
	return &PersonnelRepositoryImpl{db: db}
}

// NOTE: FindAll implements PersonnelRepository
func (p *PersonnelRepositoryImpl) FindAll() ([]models.PolicePersonnel, error) {
	var personnel []models.PolicePersonnel
	err := p.db.Find(&personnel).Error
	return personnel, err
}

// NOTE: FindById implements PersonnelRepository
func (p *PersonnelRepositoryImpl) FindById(userId uint) (*models.PolicePersonnel, error) {
	var user models.PolicePersonnel
	err := p.db.First(&user, userId).Error
	return &user, err
}

// NOTE: FindByFirstName implements PersonnelRepository
func (p *PersonnelRepositoryImpl) FindByFirstName(firstname string) (*models.PolicePersonnel, error) {
	var personnel models.PolicePersonnel
	err := p.db.Where("firstname = ?", firstname).First(&personnel).Error
	return &personnel, err
}

// NOTE: FindByLastName implements PersonnelRepository
func (p *PersonnelRepositoryImpl) FindByLastName(lastname string) (*models.PolicePersonnel, error) {
	var personnel models.PolicePersonnel
	err := p.db.Where("lastname = ?", lastname).First(&personnel).Error
	return &personnel, err
}

// NOTE: FindByIdentityCard implements PersonnelRepository
func (p *PersonnelRepositoryImpl) FindByIdentityCard(identitycard uint) (*models.PolicePersonnel, error) {
	var personnel models.PolicePersonnel
	err := p.db.Where("identitycard = ?", identitycard).First(&personnel).Error
	return &personnel, err
}

// NOTE: Save implements PersonnelRepository
func (p *PersonnelRepositoryImpl) Create(personnel *models.PolicePersonnel) error {
	return p.db.Create(&personnel).Error
}

// NOTE: Update implements PersonnelRepository
func (p *PersonnelRepositoryImpl) Update(personnel *models.PolicePersonnel) error {
	return p.db.Save(personnel).Error
}

// NOTE: Delete implements PersonnelRepository
func (p *PersonnelRepositoryImpl) Delete(personnel *models.PolicePersonnel) error {
	return p.db.Delete(personnel).Error
}
