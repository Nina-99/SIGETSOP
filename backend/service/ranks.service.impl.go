package service

import (
	"github.com/Nina-99/SIGETSOP/backend/data/request"
	"github.com/Nina-99/SIGETSOP/backend/models"
	"github.com/Nina-99/SIGETSOP/backend/repository"
	"github.com/go-playground/validator/v10"
)

type RanksServiceImpl struct {
	RanksRepository repository.RanksRepository
	Validate        *validator.Validate
}

func NewRanksServiceImpl(ranksRepository repository.RanksRepository, validate *validator.Validate) RanksService {
	return &RanksServiceImpl{
		RanksRepository: ranksRepository,
		Validate:        validate,
	}
}

// NOTE: Function Create implements RanksService
func (r *RanksServiceImpl) Create(req request.CreateRanksRequest) (string, error) {
	if err := r.Validate.Struct(req); err != nil {
		return "", err
	}
	rank := models.Ranks{Rank: req.Rank}
	if err := r.RanksRepository.Create(&rank); err != nil {
		return "", err
	}
	return "Create ranks Successfully", nil
}

// NOTE: Function Update implements RanksServiceImpl
func (r *RanksServiceImpl) Update(rankId uint, req request.CreateRanksRequest) error {
	rank, err := r.RanksRepository.FindById(rankId)
	if err != nil {
		return err
	}
	rank.Rank = req.Rank
	rank.RankAbbr = req.RankAbbr
	return r.RanksRepository.Update(rank)
}

// NOTE: Function Delete implements RanksServiceImpl
func (r *RanksServiceImpl) Delete(rankId uint) error {
	rank, err := r.RanksRepository.FindById(rankId)
	if err != nil {
		return err
	}
	return r.RanksRepository.Delete(rank)
}

// NOTE: Function FindAll implements RanksServiceImpl
func (r *RanksServiceImpl) FindAll() ([]models.Ranks, error) {
	return r.RanksRepository.FindAll()
}
