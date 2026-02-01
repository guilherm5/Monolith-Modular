package auth

import (
	"github.com/gin-gonic/gin"
	"github.com/seu-usuario/proximo-passo/pkg/config"
	"github.com/seu-usuario/proximo-passo/pkg/middleware"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, cfg *config.Config) {
	auth := router.Group("/auth")
	{
		auth.POST("/login", handler.Login)

		auth.GET("/me", middleware.Auth(cfg), handler.Me)
		auth.GET("/modulos", middleware.Auth(cfg), handler.GetModules)
		auth.GET("/empresas", middleware.Auth(cfg), handler.GetEmpresas)
	}
}
