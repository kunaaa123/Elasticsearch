package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"ESSTS/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ProductOptionHandler struct {
	svc service.ProductOptionService
}

func NewProductOptionHandler(s service.ProductOptionService) *ProductOptionHandler {
	return &ProductOptionHandler{svc: s}
}

type updateProductOptionRequest struct {
	NormalPriceTHB  *float64 `json:"normal_price_thb" binding:"required"`
	TagthaiPriceTHB *float64 `json:"tagthai_price_thb" binding:"required"`
}

func (h *ProductOptionHandler) UpdateProductOption(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product_option id"})
		return
	}

	var req updateProductOptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = h.svc.UpdateProductOption(id, req.NormalPriceTHB, req.TagthaiPriceTHB)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "product_option not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "product_option updated"})
}

func (h *ProductOptionHandler) DeleteProductOption(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product_option id"})
		return
	}

	err = h.svc.DeleteProductOption(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "product_option not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "product_option deleted"})
}
