package controllers

import (
	"commerce-api/common"
	"commerce-api/domain"

	"commerce-api/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ReviewRestApi struct {
	ReviewService services.IReviewServices
}

func (mObj *ReviewRestApi) Create(c *gin.Context) {

	defer common.PanicRecovery("ReviewRestApi", "Create")

	var payload domain.ReviewPayload

	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request payload",
		})
		return
	}

	response, err := mObj.ReviewService.Create(&payload)

	if err != nil {
		res := domain.ReviewResponse{
			Success: false,
			Code:    500,
			Message: err.Error(),
		}

		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (mObj *ReviewRestApi) Update(c *gin.Context) {

	defer common.PanicRecovery("Review", "Update")

	var payload domain.ReviewPayload

	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request payload",
		})
		return
	}

	response, err := mObj.ReviewService.Update(&payload)

	if err != nil {
		res := domain.ReviewResponse{
			Success: false,
			Code:    500,
			Message: err.Error(),
		}

		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (mObj *ReviewRestApi) GetAll(c *gin.Context) {

	defer common.PanicRecovery("ReviewRestApi", "GetAll")

	var request domain.ReviewRequest

	if err := c.ShouldBindQuery(&request); err != nil {
		c.JSON(http.StatusBadRequest, domain.ReviewResponse{
			Success: false,
			Code:    400,
			Message: "Invalid request parameters",
		})
		return
	}

	response := mObj.ReviewService.GetAll(request.ProductId)

	c.JSON(http.StatusOK, domain.ReviewResponse{
		Success: true,
		Code:    200,
		Message: "Review items fetched successfully",
		Data:    response,
	})
}

func (mObj *ReviewRestApi) Delete(c *gin.Context) {

	defer common.PanicRecovery("Review", "Delete")

	var payload domain.ReviewRequest

	if err := c.ShouldBindQuery(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request payload",
		})
		return
	}

	response, err := mObj.ReviewService.Delete(payload.Id)

	if err != nil {
		res := domain.ReviewResponse{
			Success: false,
			Code:    500,
			Message: err.Error(),
		}

		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, response)
}
