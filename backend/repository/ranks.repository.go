package repository

import "github.com/Nina-99/SIGETSOP/backend/models"

type RanksRepository interface {
	Create(rank *models.Ranks) error
	Update(rank *models.Ranks) error
	Delete(rank *models.Ranks) error
	FindById(rankId uint) (*models.Ranks, error)
	FindAll() ([]models.Ranks, error)
}
