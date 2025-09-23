package controller

import (
	"net/http"
	"strconv"

	"github.com/Nina-99/SIGETSOP/backend/data/request"
	"github.com/Nina-99/SIGETSOP/backend/data/response"
	"github.com/Nina-99/SIGETSOP/backend/service"
	"github.com/gin-gonic/gin"
)

type RoleController struct {
	roleService service.RoleService
}

func NewRoleController(service service.RoleService) *RoleController {
	return &RoleController{roleService: service}
}

// NOTE: Function of create new role
// Funcion para crear nuevo rol
func (r *RoleController) Create(ctx *gin.Context) {
	var req request.CreateRoleRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, response.Response{
			Status:  "Error",
			Message: "Invalid request body",
			Data:    err.Error(),
		})
		return
	}

	message, err := r.roleService.Create(req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, response.Response{
			Status:  "Error",
			Message: "Failed to create role",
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

// NOTE: Function of find all role
// Funcion de busqueda total de roles
func (r *RoleController) FindAll(ctx *gin.Context) {
	roles, err := r.roleService.FindAll()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, response.Response{
			Status:  "Error",
			Message: "Failed to retrieve roles",
			Data:    err.Error(),
		})
		return
	}
	var res []response.RoleResponse
	for _, role := range roles {
		res = append(res, response.RoleResponse{Id: role.Id, RoleName: role.RoleName})
	}
	ctx.JSON(http.StatusOK, response.Response{
		Status:  "Success",
		Message: "Roles retrieved successfully",
		Data:    res,
	})
}

// NOTE: Function of updated role data
// Funcion de actualizacion de datos del usuario
func (r *RoleController) Update(ctx *gin.Context) {
	idParam := ctx.Param("id")
	roleId, err := strconv.Atoi(idParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, response.Response{
			Status:  "Error",
			Message: "Invalid role Id",
			Data:    nil,
		})
		return
	}

	var req request.CreateRoleRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, response.Response{
			Status:  "Error",
			Message: "Invalid request body",
			Data:    err.Error(),
		})
		return
	}

	if err := r.roleService.Update(uint(roleId), req); err != nil {
		ctx.JSON(http.StatusInternalServerError, response.Response{
			Status:  "Error",
			Message: "Failed to update role",
			Data:    err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, response.Response{
		Status:  "Success",
		Message: "Role updated successfully",
		Data:    nil,
	})
}

// NOTE: Function of role deleted
// Funcion de eliminacion de roles
func (r *RoleController) Delete(ctx *gin.Context) {
	idParam := ctx.Param("id")
	roleId, err := strconv.Atoi(idParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, response.Response{
			Status:  "Error",
			Message: "Invalid role ID",
			Data:    nil,
		})
		return
	}
	if err := r.roleService.Delete(uint(roleId)); err != nil {
		ctx.JSON(http.StatusInternalServerError, response.Response{
			Status:  "Error",
			Message: "Failed to delete role",
			Data:    err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, response.Response{
		Status:  "Success",
		Message: "Role deleted successfully",
		Data:    nil,
	})
}
