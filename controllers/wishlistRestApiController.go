package controllers

import (
	"commerce-api/common"
	"commerce-api/domain"

	"commerce-api/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type WishlistRestApi struct {
	WishlistService services.IWishlistServices
}

func (mObj *WishlistRestApi) Create(c *gin.Context) {

	defer common.PanicRecovery("WishlistRestApi", "Create")

	var payload domain.WishlistPayload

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

	response, err := mObj.WishlistService.Create(&payload)

	if err != nil {
		res := domain.WishlistResponse{
			Success: false,
			Code:    500,
			Message: err.Error(),
		}

		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (mObj *WishlistRestApi) GetAllByUserId(c *gin.Context) {

	defer common.PanicRecovery("WishlistRestApi", "GetAllByUserId")

	userId, exists := c.Get("userId")
	if !exists {
		c.JSON(http.StatusUnauthorized, domain.WishlistResponse{
			Success: false,
			Code:    401,
			Message: "Unauthorized",
		})
		return
	}

	var request domain.WishlistRequest

	if err := c.ShouldBindQuery(&request); err != nil {
		c.JSON(http.StatusBadRequest, domain.WishlistResponse{
			Success: false,
			Code:    400,
			Message: "Invalid request parameters",
		})
		return
	}

	response := mObj.WishlistService.GetAllByUserId(userId.(string))

	c.JSON(http.StatusOK, domain.WishlistResponse{
		Success: true,
		Code:    200,
		Message: "Wishlist items fetched successfully",
		Data:    response,
	})
}

func (mObj *WishlistRestApi) Delete(c *gin.Context) {

	defer common.PanicRecovery("Wishlist", "Delete")

	var payload domain.WishlistRequest

	if err := c.ShouldBindQuery(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request payload",
		})
		return
	}

	response, err := mObj.WishlistService.Delete(payload.Id)

	if err != nil {
		res := domain.WishlistResponse{
			Success: false,
			Code:    500,
			Message: err.Error(),
		}

		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, response)
}
