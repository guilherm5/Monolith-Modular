package empresa

import (
	"github.com/gin-gonic/gin"
	"github.com/seu-usuario/proximo-passo/pkg/config"
	"github.com/seu-usuario/proximo-passo/pkg/middleware"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, cfg *config.Config) {
	empresas := router.Group("/empresas")
	empresas.Use(middleware.Auth(cfg))
	{
		empresas.GET("", handler.List)
		empresas.POST("", handler.Create)
		empresas.GET("/:id/configuracao", handler.GetConfiguracao)
		empresas.PUT("/:id/configuracao", handler.UpdateConfiguracao)
		empresas.DELETE("/:id", handler.Delete)
	}
}
