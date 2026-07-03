package controllers

import (
	"commerce-api/common"
	"commerce-api/domain"

	"commerce-api/services"
	"net/http"

	firebase "firebase.google.com/go"
	"github.com/gin-gonic/gin"
)

type UserRestApi struct {
	UserService services.IUserServices
	FireBaseApp *firebase.App
}

func (mObj *UserRestApi) Register(c *gin.Context) {
	defer common.PanicRecovery("User", "Register")

	var payload domain.UserPayload

	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request payload",
		})
		return
	}

	if payload.Email == "" || payload.Password == "" || payload.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Name, email and password are required",
		})
		return
	}

	response, err := mObj.UserService.Register(&payload)
	if err != nil {
		c.JSON(http.StatusInternalServerError, domain.UserResponse{
			Success: false,
			Code:    500,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, response)
}

func (mObj *UserRestApi) Login(c *gin.Context) {

	defer common.PanicRecovery("User", "Login")

	var payload domain.LoginPayload

	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request payload",
		})
		return
	}

	response, err := mObj.UserService.Login(&payload)

	if err != nil {
		res := domain.UserResponse{
			Success: false,
			Code:    500,
			Message: err.Error(),
		}

		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (mObj *UserRestApi) UpdateUser(c *gin.Context) {

	defer common.PanicRecovery("User", "UpdateUser")

	var payload domain.UserPayload

	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request payload",
		})
		return
	}

	userId, exists := c.Get("userId")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Unauthorized",
		})
		return
	}
	payload.Id = userId.(string)

	response, err := mObj.UserService.UpdateUser(&payload)

	if err != nil {
		res := domain.UserResponse{
			Success: false,
			Code:    500,
			Message: err.Error(),
		}

		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (mObj *UserRestApi) GetById(c *gin.Context) {

	defer common.PanicRecovery("UserRestApi", "GetUserById")

	var request domain.UserRequest

	userId, exists := c.Get("userId")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Unauthorized",
		})
		return
	}

	request.Id = userId.(string)

	response, err := mObj.UserService.GetById(request.Id)

	if err != nil {
		res := domain.UserResponse{
			Success: false,
			Code:    500,
			Message: err.Error(),
		}

		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (mObj *UserRestApi) Logout(c *gin.Context) {

	defer common.PanicRecovery("User", "Logout")

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"code":    200,
		"message": "Logged out successfully",
	})
}

func (mObj *UserRestApi) GetAllCustomers(c *gin.Context) {

	defer common.PanicRecovery("UserRestApi", "GetAllCustomers")

	var request domain.UserRequest

	if err := c.ShouldBindQuery(&request); err != nil {
		c.JSON(http.StatusBadRequest, domain.UserResponse{
			Success: false,
			Code:    400,
			Message: "Invalid request parameters",
		})
		return
	}

	response := mObj.UserService.GetAllCustomers(request)

	c.JSON(http.StatusOK, domain.UserResponse{
		Success: true,
		Code:    200,
		Message: "Customers fetched successfully",
		Data:    response,
	})
}
