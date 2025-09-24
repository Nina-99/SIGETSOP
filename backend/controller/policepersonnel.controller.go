package controller

import (
	"net/http"
	"strconv"

	"github.com/Nina-99/SIGETSOP/backend/data/request"
	"github.com/Nina-99/SIGETSOP/backend/data/response"
	"github.com/Nina-99/SIGETSOP/backend/service"
	"github.com/gin-gonic/gin"
)

type PersonnelController struct {
	personnelService service.PersonnelService
}

func NewPersonnelController(service service.PersonnelService) *PersonnelController {
	return &PersonnelController{personnelService: service}
}

// NOTE: Function of policepersonnel register
// Funcion de registro de personal policial
func (p *PersonnelController) Register(ctx *gin.Context) {
	var req request.RegisterPersonnelRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, response.Response{
			Status:  "Error",
			Message: "Invalid request body",
			Data:    err.Error(),
		})
		return
	}
	message, err := p.personnelService.Register(req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, response.Response{
			Status:  "Error",
			Message: "Failed to create PolicePersonnel",
			Data:    err.Error(),
		})
		return
	}
	ctx.JSON(http.StatusOK, response.Response{
		Status:  "Success",
		Message: message,
		Data:    nil,
	})
}

// NOTE: Function of find all PolicePersonnel
// Funcion de busqueda de todos los de Personal Policial
func (p *PersonnelController) FindAll(ctx *gin.Context) {
	personnel, err := p.personnelService.FindAll()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, response.Response{
			Status:  "Error",
			Message: "Failed to retrieve roles",
			Data:    err.Error(),
		})
		return
	}
	var res []response.PersonnelResponse
	for _, p := range personnel {
		res = append(res, response.PersonnelResponse{Id: p.Id, FirstName: p.FirstName, MiddleName: p.MiddleName, LastName: p.LastName, MaternalName: p.MaternalName, IdentityCard: p.IdentityCard, Birthdate: p.Birthdate, Genre: p.Genre, Phone: p.Phone, JoiningPolice: p.JoiningPolice, YearsOld: p.YearsOld, Scale: p.Scale, InsuredNumber: p.InsuredNumber, EmployerNumber: p.EmployerNumber, CompanyName: p.CompanyName, CurrentDestination: p.CurrentDestination, Address: p.Address, DoorNumber: p.DoorNumber, Area: p.Area, RankId: p.RankId})
	}

	ctx.JSON(http.StatusOK, response.Response{
		Status:  "Success",
		Message: "Roles retrieved successfully",
		Data:    res,
	})
}

// NOTE: Function of updated PolicePersonnel data
// Funcion de actualizacion de datos del Personal Policial
func (p *PersonnelController) Update(ctx *gin.Context) {
	idParam := ctx.Param("id")
	personnelId, err := strconv.Atoi(idParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, response.Response{
			Status:  "Error",
			Message: "Invalid PolicePersonnel Id",
			Data:    nil,
		})

	}

	var req request.RegisterPersonnelRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, response.Response{
			Status:  "Error",
			Message: "Invalid request body",
			Data:    err.Error(),
		})
		return
	}
	if err := p.personnelService.Update(uint(personnelId), req); err != nil {
		ctx.JSON(http.StatusInternalServerError, response.Response{
			Status:  "Error",
			Message: "Failed to update role",
			Data:    err.Error(),
		})
		return
	}
	ctx.JSON(http.StatusOK, response.Response{
		Status:  "Success",
		Message: "PolicePersonnel updated successfully",
		Data:    nil,
	})
}

// NOTE: Function of PolicePersonnel deleted
// Funcion de eliminacion de Personal Policial
func (p *PersonnelController) Delete(ctx *gin.Context) {
	idParam := ctx.Param("id")
	personnelId, err := strconv.Atoi(idParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, response.Response{
			Status:  "Error",
			Message: "Invalid PolicePersonnel ID",
			Data:    nil,
		})
		return
	}
	if err := p.personnelService.Delete(uint(personnelId)); err != nil {
		ctx.JSON(http.StatusInternalServerError, response.Response{
			Status:  "Error",
			Message: "Failed to delete PolicePersonnel",
			Data:    err.Error(),
		})
		return
	}
	ctx.JSON(http.StatusOK, response.Response{
		Status:  "Success",
		Message: "PolicePersonnel deleted successfully",
		Data:    nil,
	})
}

// NOTE: Function find for PolicePersonnel by FirstName
// Funcion de busqueda del Personal Policial por el nombre
func (p *PersonnelController) GetUserByFirstName(ctx *gin.Context) {
	firstname := ctx.Param("firstname")
	personnel, err := p.personnelService.FindFirstName(firstname)
	if err != nil {
		ctx.JSON(http.StatusNotFound, response.Response{
			Status:  "Error",
			Message: "PolicePersonnel not found",
			Data:    nil,
		})
		return
	}
	ctx.JSON(http.StatusOK, response.Response{
		Status:  "Success",
		Message: "PolicePersonnel find successfully",
		Data:    personnel,
	})
}

// NOTE: Function find for PolicePersonnel by LastName
// Funcion de busqueda del Personal Policial por el Apellido
func (p *PersonnelController) GetUserByLastName(ctx *gin.Context) {
	lastname := ctx.Param("lastname")
	personnel, err := p.personnelService.FindLastName(lastname)
	if err != nil {
		ctx.JSON(http.StatusNotFound, response.Response{
			Status:  "Error",
			Message: "PolicePersonnel not found",
			Data:    nil,
		})
		return
	}
	ctx.JSON(http.StatusOK, response.Response{
		Status:  "Success",
		Message: "PolicePersonnel find successfully",
		Data:    personnel,
	})
}

// NOTE: Function find for PolicePersonnel by IdentityCard
// Funcion de busqueda del Personal Policial por el numero de carnet
func (p *UserController) GetUserByFirstName(ctx *gin.Context) {
	identitycard := ctx.Param("identitycard")
	personnel, err := p.userService.FindUsername(identitycard)
	if err != nil {
		ctx.JSON(http.StatusNotFound, response.Response{
			Status:  "Error",
			Message: "PolicePersonnel not found",
			Data:    nil,
		})
		return
	}
	ctx.JSON(http.StatusOK, response.Response{
		Status:  "Success",
		Message: "PolicePersonnel find successfully",
		Data:    personnel,
	})
}
