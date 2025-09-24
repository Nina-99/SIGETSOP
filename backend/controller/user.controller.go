package controller

import (
	"net/http"
	"strconv"

	"github.com/Nina-99/SIGETSOP/backend/data/request"
	"github.com/Nina-99/SIGETSOP/backend/data/response"
	"github.com/Nina-99/SIGETSOP/backend/service"
	"github.com/gin-gonic/gin"
)

type UserController struct {
	userService service.UserService
}

func NewUserController(service service.UserService) *UserController {
	return &UserController{userService: service}
}

// NOTE: function of login
// funcion de Inicio de Sesion
func (u *UserController) Login(ctx *gin.Context) {
	var req request.LoginUserRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, response.Response{
			Status:  "Error",
			Message: "Invalid request body",
			Data:    err.Error(),
		})
		return
	}
	token, err := u.userService.Login(req)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, response.Response{
			Status:  "Error",
			Message: "Invalid Credencials",
			Data:    nil,
		})
		return
	}
	ctx.JSON(http.StatusOK, response.Response{
		Status:  "Success",
		Message: "User login successfully",
		Data:    token,
	})
}

// NOTE: Function of user register
// Funcion de registro de usuario
func (u *UserController) Register(ctx *gin.Context) {
	var req request.RegisterUserRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, response.Response{
			Status:  "Error",
			Message: "Invalid request body",
			Data:    err.Error(),
		})
		return
	}
	token, err := u.userService.Register(req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, response.Response{
			Status:  "Error",
			Message: "Failed to create user",
			Data:    err.Error(),
		})
		return
	}
	ctx.JSON(http.StatusOK, response.Response{
		Status:  "Success",
		Message: "User created successfully",
		Data:    token,
	})
}

// NOTE: Function of find all user
// Funcion de busqueda de todos los usuarios
func (u *UserController) FindAll(ctx *gin.Context) {
	users, err := u.userService.FindAll()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, response.Response{
			Status:  "Error",
			Message: "Failed to retrieve users",
			Data:    err.Error(),
		})
		return
	}
	var res []response.UserResponse
	for _, u := range users {
		res = append(res, response.UserResponse{Id: u.Id, Username: u.Username, Email: u.Email})
	}

	ctx.JSON(http.StatusOK, response.Response{
		Status:  "Success",
		Message: "Users retrieved successfully",
		Data:    res,
	})
}

// NOTE: Function of updated user data
// Funcion de actualizacion de datos del usuario
func (u *UserController) Update(ctx *gin.Context) {
	idParam := ctx.Param("id")
	userId, err := strconv.Atoi(idParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, response.Response{
			Status:  "Error",
			Message: "Invalid user Id",
			Data:    nil,
		})

	}

	var req request.RegisterUserRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, response.Response{
			Status:  "Error",
			Message: "Invalid request body",
			Data:    err.Error(),
		})
		return
	}
	if err := u.userService.Update(uint(userId), req); err != nil {
		ctx.JSON(http.StatusInternalServerError, response.Response{
			Status:  "Error",
			Message: "Failed to update user",
			Data:    err.Error(),
		})
		return
	}
	ctx.JSON(http.StatusOK, response.Response{
		Status:  "Success",
		Message: "User updated successfully",
		Data:    nil,
	})
}

// NOTE: Function of user deleted
// Funcion de eliminacion de usuario
func (u *UserController) Delete(ctx *gin.Context) {
	idParam := ctx.Param("id")
	userId, err := strconv.Atoi(idParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, response.Response{
			Status:  "Error",
			Message: "Invalid user ID",
			Data:    nil,
		})
		return
	}
	if err := u.userService.Delete(uint(userId)); err != nil {
		ctx.JSON(http.StatusInternalServerError, response.Response{
			Status:  "Error",
			Message: "Failed to delete user",
			Data:    err.Error(),
		})
		return
	}
	ctx.JSON(http.StatusOK, response.Response{
		Status:  "Success",
		Message: "User deleted successfully",
		Data:    nil,
	})
}

// NOTE: Function find for user by email
// Funcion de busqueda de usuarios por email
func (u *UserController) GetUserByUsername(ctx *gin.Context) {
	username := ctx.Param("username")
	user, err := u.userService.FindUsername(username)
	if err != nil {
		ctx.JSON(http.StatusNotFound, response.Response{
			Status:  "Error",
			Message: "User not found",
			Data:    nil,
		})
		return
	}
	ctx.JSON(http.StatusOK, response.Response{
		Status:  "Success",
		Message: "User find successfully",
		Data:    user,
	})
}
