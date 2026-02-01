package compra

import (
	"github.com/gin-gonic/gin"
	"github.com/seu-usuario/proximo-passo/pkg/config"
	"github.com/seu-usuario/proximo-passo/pkg/middleware"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, cfg *config.Config) {
	compras := router.Group("/compras")
	compras.Use(middleware.Auth(cfg))
	{
		compras.GET("", handler.List)
		compras.GET("/disponiveis", handler.ListByProdutoEmpresa)
		compras.POST("", handler.Create)
		compras.DELETE("/:id", handler.Delete)
	}
}
