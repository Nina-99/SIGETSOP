package service

import (
	"github.com/Nina-99/SIGETSOP/backend/data/request"
	"github.com/Nina-99/SIGETSOP/backend/models"
)

type RanksService interface {
	Create(req request.CreateRanksRequest) (string, error)
	Update(rankId uint, req request.CreateRanksRequest) error
	Delete(rankId uint) error
	FindAll() ([]models.Ranks, error)
}
