package venda

import (
	"github.com/gin-gonic/gin"
	"github.com/seu-usuario/proximo-passo/pkg/config"
	"github.com/seu-usuario/proximo-passo/pkg/middleware"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, cfg *config.Config) {
	vendas := router.Group("/vendas")
	vendas.Use(middleware.Auth(cfg))
	{
		vendas.GET("", handler.List)
		vendas.POST("", handler.Create)
		vendas.DELETE("/:id", handler.Delete)
	}
}

