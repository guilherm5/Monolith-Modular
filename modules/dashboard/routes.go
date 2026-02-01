package dashboard

import (
	"github.com/gin-gonic/gin"
	"github.com/seu-usuario/proximo-passo/pkg/config"
	"github.com/seu-usuario/proximo-passo/pkg/middleware"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, cfg *config.Config) {
	dashboard := router.Group("/dashboard")
	dashboard.Use(middleware.Auth(cfg))
	{
		dashboard.GET("", handler.GetDashboard)
	}
}

