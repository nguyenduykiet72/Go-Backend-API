package controllers

import (
	"go-ecommerce-backend-api/internal/services"

	"github.com/gin-gonic/gin"
)

type UserController struct {
	userService *services.UserService
}

func NewUserController() *UserController {
	return &UserController{
		userService: services.NewUserService(),
	}
}

func (uc *UserController) GetUserById(c *gin.Context) {
	//response.SuccessResponse(c, 20001, []string{"Elliot", "Henry"})
	//response.ErrorResponse(c, 20003, "Hehehe")
}
