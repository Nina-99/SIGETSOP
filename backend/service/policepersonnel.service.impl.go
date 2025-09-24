package service

import (
	"github.com/Nina-99/SIGETSOP/backend/data/request"
	"github.com/Nina-99/SIGETSOP/backend/models"
	"github.com/Nina-99/SIGETSOP/backend/repository"
	"github.com/go-playground/validator/v10"
)

type PersonnelServiceImpl struct {
	PersonnelRepository repository.PersonnelRepository
	Validate            *validator.Validate
}

func NewPersonnelServiceImpl(personnelRepository repository.PersonnelRepository, validate *validator.Validate) PersonnelService {
	return &PersonnelServiceImpl{
		PersonnelRepository: personnelRepository,
		Validate:            validate,
	}
}

// NOTE: Register implements UserService
func (p *PersonnelServiceImpl) Register(req request.RegisterPersonnelRequest) (string, error) {
	if err := p.Validate.Struct(req); err != nil {
		return "", err
	}
	personnel := models.PolicePersonnel{FirstName: req.FirstName, MiddleName: req.MiddleName, LastName: req.LastName, MaternalName: req.MaternalName, IdentityCard: req.IdentityCard, Birthdate: req.Birthdate, Genre: req.Genre, Phone: req.Phone, JoiningPolice: req.JoiningPolice, YearsOld: req.YearsOld, Scale: req.Scale, InsuredNumber: req.InsuredNumber, EmployerNumber: req.EmployerNumber, CompanyName: req.CompanyName, CurrentDestination: req.CurrentDestination, Address: req.Address, DoorNumber: req.DoorNumber, Area: req.Area, RankId: req.RankId}
	if err := p.PersonnelRepository.Create(&personnel); err != nil {
		return "", err
	}
	return "Register PolicePersonnel Successfully", nil
}

// NOTE: Update implements PersonnelServiceImpl
func (p *PersonnelServiceImpl) Update(personnelId uint, req request.RegisterPersonnelRequest) error {
	personnel, err := p.PersonnelRepository.FindById(personnelId)
	if err != nil {
		return err
	}
	personnel.FirstName = req.FirstName
	personnel.MiddleName = req.MiddleName
	personnel.LastName = req.LastName
	personnel.MaternalName = req.MaternalName
	personnel.IdentityCard = req.IdentityCard
	personnel.Birthdate = req.Birthdate
	personnel.Genre = req.Genre
	personnel.Phone = req.Phone
	personnel.JoiningPolice = req.JoiningPolice
	personnel.YearsOld = req.YearsOld
	personnel.Scale = req.Scale
	personnel.InsuredNumber = req.InsuredNumber
	personnel.EmployerNumber = req.EmployerNumber
	personnel.CompanyName = req.CompanyName
	personnel.CurrentDestination = req.CurrentDestination
	personnel.Address = req.Address
	personnel.DoorNumber = req.DoorNumber
	personnel.Area = req.Area
	personnel.RankId = req.RankId
	return p.PersonnelRepository.Update(personnel)
}

// NOTE: Delete personnel implements PersonnelService
func (p *PersonnelServiceImpl) Delete(personnelId uint) error {
	personnel, err := p.PersonnelRepository.FindById(personnelId)
	if err != nil {
		return err
	}
	return p.PersonnelRepository.Delete(personnel)
}

// NOTE: FindAll personnel implements PersonnelService
func (p *PersonnelServiceImpl) FindAll() ([]models.PolicePersonnel, error) {
	return p.PersonnelRepository.FindAll()
}

// NOTE: FindFirstName personnel implements PersonnelService
func (p *PersonnelServiceImpl) FindFirstName(FirstName string) (*models.PolicePersonnel, error) {
	return p.PersonnelRepository.FindByFirstName(FirstName)
}

// NOTE: FindLastName personnel implements PersonnelService
func (p *PersonnelServiceImpl) FindLastName(LastName string) (*models.PolicePersonnel, error) {
	return p.PersonnelRepository.FindByLastName(LastName)
}

// NOTE: FindLastName personnel implements PersonnelService
func (p *PersonnelServiceImpl) FindIdentityCard(IdentityCard uint) (*models.PolicePersonnel, error) {
	return p.PersonnelRepository.FindByIdentityCard(IdentityCard)
}
