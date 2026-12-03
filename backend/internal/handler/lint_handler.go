package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ppint/assignment/backend/internal/model"
	"github.com/ppint/assignment/backend/internal/service"
)

type LintHandler struct {
	service *service.LintService
}

func NewLintHandler(service *service.LintService) *LintHandler {
	return &LintHandler{
		service: service,
	}
}

// @Summary Code Snippet Linter
// @Description Find bug and suggest improvements, fixes
// @Tags lint
// @Accept json
// @Produce json
// @Param request body model.LintRequest true "Code to analyze"
// @Success 200 {object} model.LintResponse
// @Failure 400 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /api/lint [post]
func (h *LintHandler) LintHandler(c *gin.Context) {
	var req model.LintRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: err.Error()})
		return
	}

	res, err := h.service.LintCode(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, res)
}
