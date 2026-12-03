package router

import (
	"github.com/gin-gonic/gin"
	"github.com/ppint/assignment/backend/internal/handler"
	"github.com/ppint/assignment/backend/internal/model"
	swagger "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func SetupRouter(lintHandler *handler.LintHandler) *gin.Engine {
	r := gin.Default()

	r.GET("/health", HealthHandler)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swagger.Handler))

	api := r.Group("/api")
	{
		api.POST("/lint", lintHandler.LintHandler)
	}

	return r
}

// @Summary Check API health
// @Tags health
// @Produce json
// @Success 200 {object} model.HealthResponse
// @Router /health [get]
func HealthHandler(c *gin.Context) {
	c.JSON(200, model.HealthResponse{Status: "ok"})
}
