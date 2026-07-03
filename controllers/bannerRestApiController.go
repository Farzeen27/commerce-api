package controllers

import (
	"commerce-api/common"
	"commerce-api/domain"

	"commerce-api/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type BannerRestApi struct {
	BannerService services.IBannerServices
}

func (mObj *BannerRestApi) Create(c *gin.Context) {

	defer common.PanicRecovery("BannerRestApi", "Create")

	var payload domain.BannerPayload

	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request payload",
		})
		return
	}

	response, err := mObj.BannerService.Create(&payload)

	if err != nil {
		res := domain.BannerResponse{
			Success: false,
			Code:    500,
			Message: err.Error(),
		}

		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (mObj *BannerRestApi) Update(c *gin.Context) {

	defer common.PanicRecovery("BannerRestApi", "Update")

	var payload domain.BannerPayload

	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request payload",
		})
		return
	}

	response, err := mObj.BannerService.Update(&payload)

	if err != nil {
		res := domain.BannerResponse{
			Success: false,
			Code:    500,
			Message: err.Error(),
		}

		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (mObj *BannerRestApi) GetAll(c *gin.Context) {

	defer common.PanicRecovery("BannerRestApi", "GetAll")

	var request domain.BannerRequest

	if err := c.ShouldBindQuery(&request); err != nil {
		c.JSON(http.StatusBadRequest, domain.BannerResponse{
			Success: false,
			Code:    400,
			Message: "Invalid request parameters",
		})
		return
	}

	response := mObj.BannerService.GetAll(request.Title)

	c.JSON(http.StatusOK, domain.BannerResponse{
		Success: true,
		Code:    200,
		Message: "Banner fetched successfully",
		Data:    response,
	})
}

func (mObj *BannerRestApi) Delete(c *gin.Context) {

	defer common.PanicRecovery("Banner", "Delete")

	var payload domain.BannerRequest

	if err := c.ShouldBindQuery(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request payload",
		})
		return
	}

	response, err := mObj.BannerService.Delete(payload.Id)

	if err != nil {
		res := domain.BannerResponse{
			Success: false,
			Code:    500,
			Message: err.Error(),
		}

		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, response)
}
