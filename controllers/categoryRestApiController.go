package controllers

import (
	"commerce-api/common"
	"commerce-api/domain"

	"commerce-api/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type CategoryRestApi struct {
	CategoryService services.ICategoryServices
}

func (mObj *CategoryRestApi) Create(c *gin.Context) {

	defer common.PanicRecovery("CategoryRestApi", "Create")

	var payload domain.CategoryPayload

	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request payload",
		})
		return
	}

	response, err := mObj.CategoryService.Create(&payload)

	if err != nil {
		res := domain.CategoryResponse{
			Success: false,
			Code:    500,
			Message: err.Error(),
		}

		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (mObj *CategoryRestApi) Update(c *gin.Context) {

	defer common.PanicRecovery("CategoryRestApi", "Update")

	var payload domain.CategoryPayload

	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request payload",
		})
		return
	}

	response, err := mObj.CategoryService.Update(&payload)

	if err != nil {
		res := domain.CategoryResponse{
			Success: false,
			Code:    500,
			Message: err.Error(),
		}

		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (mObj *CategoryRestApi) GetById(c *gin.Context) {

	defer common.PanicRecovery("CategoryRestApi", "GetById")

	var request domain.CategoryRequest

	if err := c.ShouldBindQuery(&request); err != nil {
		c.JSON(http.StatusBadRequest, domain.CategoryResponse{
			Success: false,
			Code:    400,
			Message: "Invalid request parameters",
		})
		return
	}

	response, err := mObj.CategoryService.GetById(request.Id)

	if err != nil {
		res := domain.CategoryResponse{
			Success: false,
			Code:    500,
			Message: err.Error(),
		}

		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (mObj *CategoryRestApi) GetAll(c *gin.Context) {

	defer common.PanicRecovery("CategoryRestApi", "GetAll")

	var request domain.CategoryRequest

	if err := c.ShouldBindQuery(&request); err != nil {
		c.JSON(http.StatusBadRequest, domain.CategoryResponse{
			Success: false,
			Code:    400,
			Message: "Invalid request parameters",
		})
		return
	}

	response := mObj.CategoryService.GetAll(request.Name)

	c.JSON(http.StatusOK, domain.CategoryResponse{
		Success: true,
		Code:    200,
		Message: "Categories fetched successfully",
		Data:    response,
	})
}

func (mObj *CategoryRestApi) Delete(c *gin.Context) {

	defer common.PanicRecovery("Category", "Delete")

	var payload domain.CategoryRequest

	if err := c.ShouldBindQuery(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request payload",
		})
		return
	}

	response, err := mObj.CategoryService.Delete(payload.Id)

	if err != nil {
		res := domain.CategoryResponse{
			Success: false,
			Code:    500,
			Message: err.Error(),
		}

		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, response)
}
