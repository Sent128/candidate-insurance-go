package router

import (
	"net/http"

	"github.com/Sent128/candidate-insurance-go.git/internal/infrastructure/http/handler"
	"github.com/Sent128/candidate-insurance-go.git/internal/infrastructure/http/middleware"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func New(customerHandler *handler.CustomerHandler, policyHandler *handler.PolicyHandler) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.ErrorHandler())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	v1 := r.Group("/api/v1")
	customerHandler.RegisterRoutes(v1)
	policyHandler.RegisterRoutes(v1)
	return r
}
