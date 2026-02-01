package produto

import (
	"github.com/gin-gonic/gin"
	"github.com/seu-usuario/proximo-passo/pkg/config"
	"github.com/seu-usuario/proximo-passo/pkg/middleware"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, cfg *config.Config) {
	produtos := router.Group("/produtos")
	produtos.Use(middleware.Auth(cfg))
	{
		produtos.GET("", handler.List)
		produtos.POST("", handler.Create)
		produtos.GET("/:id", handler.GetByID)
		produtos.PUT("/:id", handler.Update)
		produtos.DELETE("/:id", handler.Delete)

		produtos.GET("/categorias", handler.ListCategories)
		produtos.POST("/categorias", handler.CreateCategory)
		produtos.DELETE("/categorias/:id", handler.DeleteCategory)
	}
}
