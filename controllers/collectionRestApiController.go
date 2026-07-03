package controllers

import (
	"commerce-api/common"
	"commerce-api/domain"

	"commerce-api/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type CollectionRestApi struct {
	CollectionService services.ICollectionServices
}

func (mObj *CollectionRestApi) Create(c *gin.Context) {

	defer common.PanicRecovery("CollectionRestApi", "Create")

	var payload domain.CollectionPayload

	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request payload",
		})
		return
	}

	response, err := mObj.CollectionService.Create(&payload)

	if err != nil {
		res := domain.CollectionResponse{
			Success: false,
			Code:    500,
			Message: err.Error(),
		}

		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (mObj *CollectionRestApi) Update(c *gin.Context) {

	defer common.PanicRecovery("CollectionRestApi", "Update")

	var payload domain.CollectionPayload

	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request payload",
		})
		return
	}

	response, err := mObj.CollectionService.Update(&payload)

	if err != nil {
		res := domain.CollectionResponse{
			Success: false,
			Code:    500,
			Message: err.Error(),
		}

		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (mObj *CollectionRestApi) GetAll(c *gin.Context) {

	defer common.PanicRecovery("CollectionRestApi", "GetAll")

	response := mObj.CollectionService.GetAll()

	c.JSON(http.StatusOK, domain.CollectionResponse{
		Success: true,
		Code:    200,
		Message: "Collection items fetched successfully",
		Data:    response,
	})
}

func (mObj *CollectionRestApi) Delete(c *gin.Context) {

	defer common.PanicRecovery("Collection", "Delete")

	var payload domain.CollectionRequest

	if err := c.ShouldBindQuery(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request payload",
		})
		return
	}

	response, err := mObj.CollectionService.Delete(payload.Id)

	if err != nil {
		res := domain.CollectionResponse{
			Success: false,
			Code:    500,
			Message: err.Error(),
		}

		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, response)
}
