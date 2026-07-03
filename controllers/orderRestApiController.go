package controllers

import (
	"commerce-api/common"
	"commerce-api/domain"

	"commerce-api/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type OrderRestApi struct {
	OrderService services.IOrderServices
}

func (mObj *OrderRestApi) Create(c *gin.Context) {

	defer common.PanicRecovery("OrderRestApi", "Create")

	var payload domain.OrderPayload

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

	response, err := mObj.OrderService.Create(&payload)

	if err != nil {
		res := domain.OrderResponse{
			Success: false,
			Code:    500,
			Message: err.Error(),
		}

		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (mObj *OrderRestApi) GetAllByUserId(c *gin.Context) {

	defer common.PanicRecovery("OrderRestApi", "GetAllByUserId")

	userId, exists := c.Get("userId")
	if !exists {
		c.JSON(http.StatusUnauthorized, domain.OrderResponse{
			Success: false,
			Code:    401,
			Message: "Unauthorized",
		})
		return
	}

	var request domain.OrderRequest

	if err := c.ShouldBindQuery(&request); err != nil {
		c.JSON(http.StatusBadRequest, domain.OrderResponse{
			Success: false,
			Code:    400,
			Message: "Invalid request parameters",
		})
		return
	}

	response := mObj.OrderService.GetAllByUserId(userId.(string))

	c.JSON(http.StatusOK, domain.OrderResponse{
		Success: true,
		Code:    200,
		Message: "Order items fetched successfully",
		Data:    response,
	})
}

func (mObj *OrderRestApi) VerifyPayment(c *gin.Context) {

	defer common.PanicRecovery("OrderRestApi", "VerifyPayment")

	var payload domain.VerifyOrderRequest

	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request payload",
		})
		return
	}

	response, err := mObj.OrderService.VerifyPayment(&payload)

	if err != nil {
		res := domain.OrderResponse{
			Success: false,
			Code:    500,
			Message: err.Error(),
		}

		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (mObj *OrderRestApi) UpdateDeliveryStatus(c *gin.Context) {

	defer common.PanicRecovery("OrderRestApi", "UpdateDeliveryStatus")

	var payload domain.OrderRequest

	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request payload",
		})
		return
	}

	response, err := mObj.OrderService.UpdateDeliveryStatus(&payload)

	if err != nil {
		res := domain.OrderResponse{
			Success: false,
			Code:    500,
			Message: err.Error(),
		}

		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (mObj *OrderRestApi) Cancel(c *gin.Context) {

	defer common.PanicRecovery("OrderRestApi", "Cancel")

	var payload domain.OrderRequest

	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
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

	response, err := mObj.OrderService.Cancel(&payload)

	if err != nil {
		res := domain.OrderResponse{
			Success: false,
			Code:    500,
			Message: err.Error(),
		}

		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, response)
}
