package router

import (
	"github.com/gin-gonic/gin"
	"github.com/ppint/assignment/backend/internal/handler"
)

func SetupRouter(lintHandler *handler.LintHandler) *gin.Engine {
	r := gin.Default()

    r.GET("/health", func(c *gin.Context) {
        c.JSON(200, gin.H{
            "status": "ok",
        })
    })

	api := r.Group("/api")
	{
		api.POST("/lint", lintHandler.LintHandler)
	}

	return r
}