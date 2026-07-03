package controllers

import (
	"commerce-api/common"
	"commerce-api/domain"

	"commerce-api/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ProductRestApi struct {
	ProductService services.IProductServices
}

func (mObj *ProductRestApi) Create(c *gin.Context) {

	defer common.PanicRecovery("Product", "Create")

	var payload domain.ProductPayload

	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request payload",
		})
		return
	}

	response, err := mObj.ProductService.Create(&payload)

	if err != nil {
		res := domain.ProductResponse{
			Success: false,
			Code:    500,
			Message: err.Error(),
		}

		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (mObj *ProductRestApi) Update(c *gin.Context) {

	defer common.PanicRecovery("Product", "Update")

	var payload domain.ProductPayload

	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request payload",
		})
		return
	}

	response, err := mObj.ProductService.Update(&payload)

	if err != nil {
		res := domain.ProductResponse{
			Success: false,
			Code:    500,
			Message: err.Error(),
		}

		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (mObj *ProductRestApi) GetProductByBarcode(c *gin.Context) {

	defer common.PanicRecovery("Product", "GetProductByBarcode")

	var request domain.ProductRequest

	if err := c.ShouldBindQuery(&request); err != nil {
		c.JSON(http.StatusBadRequest, domain.ProductResponse{
			Success: false,
			Code:    400,
			Message: "Invalid request parameters",
		})
		return
	}

	if request.Barcode == "" {
		c.JSON(http.StatusBadRequest, domain.ProductResponse{
			Success: false,
			Code:    400,
			Message: "Barcode is required",
		})
		return
	}

	response, err := mObj.ProductService.GetProductByBarcode(request)

	if err != nil {
		res := domain.ProductResponse{
			Success: false,
			Code:    500,
			Message: err.Error(),
		}

		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (mObj *ProductRestApi) Delete(c *gin.Context) {

	defer common.PanicRecovery("Product", "Delete")

	var payload domain.ProductRequest

	if err := c.ShouldBindQuery(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request payload",
		})
		return
	}

	response, err := mObj.ProductService.Delete(payload.Id)

	if err != nil {
		res := domain.ProductResponse{
			Success: false,
			Code:    500,
			Message: err.Error(),
		}

		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (mObj *ProductRestApi) GetAll(c *gin.Context) {

	defer common.PanicRecovery("Product", "GetAll")

	var request domain.ProductRequest

	if err := c.ShouldBindQuery(&request); err != nil {
		c.JSON(http.StatusBadRequest, domain.ProductResponse{
			Success: false,
			Code:    400,
			Message: "Invalid request parameters",
		})
		return
	}

	response := mObj.ProductService.GetAll(request)

	c.JSON(http.StatusOK, domain.ProductResponse{
		Success: true,
		Code:    200,
		Message: "Products fetched successfully",
		Data:    response,
	})
}
