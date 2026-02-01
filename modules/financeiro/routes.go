package financeiro

import (
	"github.com/gin-gonic/gin"
	"github.com/seu-usuario/proximo-passo/pkg/config"
	"github.com/seu-usuario/proximo-passo/pkg/middleware"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, cfg *config.Config) {
	financeiro := router.Group("/financeiro")
	financeiro.Use(middleware.Auth(cfg))
	{
		financeiro.GET("", handler.List)
		financeiro.GET("/categorias", handler.ListCategorias)
		financeiro.POST("", handler.Create)
		financeiro.DELETE("/:id", handler.Delete)
	}
}
