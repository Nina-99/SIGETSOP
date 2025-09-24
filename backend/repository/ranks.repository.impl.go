package repository

import (
	"github.com/Nina-99/SIGETSOP/backend/models"
	"gorm.io/gorm"
)

type RanksRepositoryImpl struct {
	db *gorm.DB
}

func NewRankRepositoryImpl(db *gorm.DB) RanksRepository {
	return &RanksRepositoryImpl{db: db}
}

// NOTE: Function FindAll implements RanksRepository
func (r *RanksRepositoryImpl) FindAll() ([]models.Ranks, error) {
	var ranks []models.Ranks
	err := r.db.Find(&ranks).Error
	return ranks, err
}

// NOTE: Function FindById implements RanksRepository
func (r *RanksRepositoryImpl) FindById(rankId uint) (*models.Ranks, error) {
	var rank models.Ranks
	err := r.db.First(&rank, rankId).Error
	return &rank, err
}

// NOTE: Function Save implements RanksRepository
func (r *RanksRepositoryImpl) Create(rank *models.Ranks) error {
	return r.db.Create(&rank).Error
}

// NOTE: Function Update implements RanksRepository
func (r *RanksRepositoryImpl) Update(rank *models.Ranks) error {
	return r.db.Save(rank).Error
}

// NOTE: Function Delete implements RanksRepository
func (r *RanksRepositoryImpl) Delete(rank *models.Ranks) error {
	return r.db.Delete(rank).Error
}
