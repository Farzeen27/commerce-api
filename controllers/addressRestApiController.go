package controllers

import (
	"commerce-api/common"
	"commerce-api/domain"

	"commerce-api/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AddressRestApi struct {
	AddressService services.IAddressServices
}

func (mObj *AddressRestApi) Create(c *gin.Context) {

	defer common.PanicRecovery("AddressRestApi", "Create")

	var payload domain.AddressPayload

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
	payload.UserId = userId.(string)

	response, err := mObj.AddressService.Create(&payload)

	if err != nil {
		res := domain.AddressResponse{
			Success: false,
			Code:    500,
			Message: err.Error(),
		}

		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (mObj *AddressRestApi) Update(c *gin.Context) {

	defer common.PanicRecovery("AddressRestApi", "Update")

	var payload domain.AddressPayload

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
	payload.UserId = userId.(string)

	response, err := mObj.AddressService.Update(&payload)

	if err != nil {
		res := domain.AddressResponse{
			Success: false,
			Code:    500,
			Message: err.Error(),
		}

		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (mObj *AddressRestApi) GetAllByUserId(c *gin.Context) {

	defer common.PanicRecovery("AddressRestApi", "GetAllByUserId")

	userId, exists := c.Get("userId")
	if !exists {
		c.JSON(http.StatusUnauthorized, domain.AddressResponse{
			Success: false,
			Code:    401,
			Message: "Unauthorized",
		})
		return
	}

	var request domain.AddressRequest

	if err := c.ShouldBindQuery(&request); err != nil {
		c.JSON(http.StatusBadRequest, domain.AddressResponse{
			Success: false,
			Code:    400,
			Message: "Invalid request parameters",
		})
		return
	}

	response := mObj.AddressService.GetAllByUserId(userId.(string))

	c.JSON(http.StatusOK, domain.AddressResponse{
		Success: true,
		Code:    200,
		Message: "Addresses fetched successfully",
		Data:    response,
	})
}

func (mObj *AddressRestApi) Delete(c *gin.Context) {

	defer common.PanicRecovery("AddressRestApi", "Delete")

	var payload domain.AddressRequest

	if err := c.ShouldBindQuery(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request payload",
		})
		return
	}

	response, err := mObj.AddressService.Delete(payload.Id)

	if err != nil {
		res := domain.AddressResponse{
			Success: false,
			Code:    500,
			Message: err.Error(),
		}

		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, response)
}
