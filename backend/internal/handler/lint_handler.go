package handler

import (
	"net/http"
	"github.com/gin-gonic/gin"
	model "github.com/ppint/assignment/backend/internal/model"
	service "github.com/ppint/assignment/backend/internal/service"

)

type LintHandler struct {
	service *service.LintService
}

func NewLintHandler(service *service.LintService) *LintHandler {
	return &LintHandler{
		service: service,
	}
}

func (h *LintHandler) LintHandler(c *gin.Context) {
	var req model.LintRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := h.service.LintCode(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, res)
}