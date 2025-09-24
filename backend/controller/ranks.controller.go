package controller

import (
	"net/http"
	"strconv"

	"github.com/Nina-99/SIGETSOP/backend/data/request"
	"github.com/Nina-99/SIGETSOP/backend/data/response"
	"github.com/Nina-99/SIGETSOP/backend/service"
	"github.com/gin-gonic/gin"
)

type RanksController struct {
	ranksService service.RanksService
}

func NewRanksController(service service.RanksService) *RanksController {
	return &RanksController{ranksService: service}
}

// NOTE: Function of create new rank
// Funcion para crear nuevo grado
func (r *RanksController) Create(ctx *gin.Context) {
	var req request.CreateRanksRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, response.Response{
			Status:  "Error",
			Message: "Invalid request body",
			Data:    err.Error(),
		})
		return
	}

	message, err := r.ranksService.Create(req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, response.Response{
			Status:  "Error",
			Message: "Failed to create ranks",
			Data:    err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusCreated, response.Response{
		Status:  "Success",
		Message: message,
		Data:    nil,
	})
}

// NOTE: Function of find all ranks
// Funcion de busqueda total de grados
func (r *RanksController) FindAll(ctx *gin.Context) {
	ranks, err := r.ranksService.FindAll()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, response.Response{
			Status:  "Error",
			Message: "Failed to retrieve ranks",
			Data:    err.Error(),
		})
		return
	}
	var res []response.RanksResponse
	for _, rank := range ranks {
		res = append(res, response.RanksResponse{Id: rank.Id, Rank: rank.Rank, RankAbbr: rank.RankAbbr})
	}
	ctx.JSON(http.StatusOK, response.Response{
		Status:  "Success",
		Message: "Ranks retrieved successfully",
		Data:    res,
	})
}

// NOTE: Function of updated ranks data
// Funcion de actualizacion de datos de los grados
func (r *RanksController) Update(ctx *gin.Context) {
	idParam := ctx.Param("id")
	rankId, err := strconv.Atoi(idParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, response.Response{
			Status:  "Error",
			Message: "Invalid rank Id",
			Data:    nil,
		})
		return
	}

	var req request.CreateRanksRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, response.Response{
			Status:  "Error",
			Message: "Invalid request body",
			Data:    err.Error(),
		})
		return
	}

	if err := r.ranksService.Update(uint(rankId), req); err != nil {
		ctx.JSON(http.StatusInternalServerError, response.Response{
			Status:  "Error",
			Message: "Failed to update ranks",
			Data:    err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, response.Response{
		Status:  "Success",
		Message: "Ranks updated successfully",
		Data:    nil,
	})
}

// NOTE: Function of ranks deleted
// Funcion de eliminacion de grados
func (r *RanksController) Delete(ctx *gin.Context) {
	idParam := ctx.Param("id")
	rankId, err := strconv.Atoi(idParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, response.Response{
			Status:  "Error",
			Message: "Invalid rank ID",
			Data:    nil,
		})
		return
	}
	if err := r.ranksService.Delete(uint(rankId)); err != nil {
		ctx.JSON(http.StatusInternalServerError, response.Response{
			Status:  "Error",
			Message: "Failed to delete ranks",
			Data:    err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, response.Response{
		Status:  "Success",
		Message: "Ranks deleted successfully",
		Data:    nil,
	})
}
