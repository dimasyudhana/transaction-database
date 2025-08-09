package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type DiscountHandler struct {
	discountUsecase DiscountUsecase
}

func NewDiscountHandler(discountUsecase DiscountUsecase) *DiscountHandler {
	return &DiscountHandler{discountUsecase: discountUsecase}
}

// ConvertPointsAsDiscount godocs
// @Tags         discount
// @Accept       json
// @Produce      json
// @Param request body ConvertPointsRequest true "Payload"
// @Success      200 {object} SuccessResponse
// @Failure      400 {object} ErrorResponse
// @Failure      500 {object} ErrorResponse
// @Router       /convert-points [post]
func (h *DiscountHandler) ConvertPointsAsDiscount(c *gin.Context) {

	var payload ConvertPointsRequest

	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Status:  "error",
			Message: err.Error(),
		})
		return
	}

	err := h.discountUsecase.AddDiscount(c.Request.Context(), payload.UserId, payload.Points)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Status:  "internal server error",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, SuccessResponse{
		Status:  "success",
		Message: "points converted to discount successfully",
	})
}
