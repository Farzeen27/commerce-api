package controllers

import (
	"commerce-api/common"
	"commerce-api/domain"

	"commerce-api/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type CartRestApi struct {
	CartService services.ICartServices
}

func (mObj *CartRestApi) Create(c *gin.Context) {

	defer common.PanicRecovery("CartRestApi", "Create")

	var payload domain.CartPayload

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

	response, err := mObj.CartService.Create(&payload)

	if err != nil {
		res := domain.CartResponse{
			Success: false,
			Code:    500,
			Message: err.Error(),
		}

		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (mObj *CartRestApi) Update(c *gin.Context) {

	defer common.PanicRecovery("CartRestApi", "Update")

	var payload domain.CartPayload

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

	response, err := mObj.CartService.Update(&payload)

	if err != nil {
		res := domain.CartResponse{
			Success: false,
			Code:    500,
			Message: err.Error(),
		}

		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (mObj *CartRestApi) GetAllByUserId(c *gin.Context) {

	defer common.PanicRecovery("CartRestApi", "GetAllByUserId")

	userId, exists := c.Get("userId")
	if !exists {
		c.JSON(http.StatusUnauthorized, domain.CartResponse{
			Success: false,
			Code:    401,
			Message: "Unauthorized",
		})
		return
	}

	var request domain.CartRequest

	if err := c.ShouldBindQuery(&request); err != nil {
		c.JSON(http.StatusBadRequest, domain.CartResponse{
			Success: false,
			Code:    400,
			Message: "Invalid request parameters",
		})
		return
	}

	response := mObj.CartService.GetAllByUserId(userId.(string))

	c.JSON(http.StatusOK, domain.CartResponse{
		Success: true,
		Code:    200,
		Message: "Cart items fetched successfully",
		Data:    response,
	})
}
