package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"ESSTS/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type InterestHandler struct {
	svc service.InterestService
}

func NewInterestHandler(s service.InterestService) *InterestHandler { return &InterestHandler{svc: s} }

type updateInterestRequest struct {
	Name map[string]string `json:"name" binding:"required"`
}

func (h *InterestHandler) UpdateInterest(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid interest id"})
		return
	}

	var req updateInterestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = h.svc.UpdateInterest(id, req.Name)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "interest not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "interest updated"})
}

func (h *InterestHandler) DeleteInterest(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid interest id"})
		return
	}

	err = h.svc.DeleteInterest(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "interest not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "interest deleted"})
}
