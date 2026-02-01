package routes

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	"github.com/seu-usuario/proximo-passo/modules/auth"
	"github.com/seu-usuario/proximo-passo/modules/compra"
	"github.com/seu-usuario/proximo-passo/modules/dashboard"
	"github.com/seu-usuario/proximo-passo/modules/empresa"
	"github.com/seu-usuario/proximo-passo/modules/financeiro"
	"github.com/seu-usuario/proximo-passo/modules/produto"
	"github.com/seu-usuario/proximo-passo/modules/venda"
	"github.com/seu-usuario/proximo-passo/pkg/config"
	"github.com/seu-usuario/proximo-passo/pkg/logger"
)

func Setup(router *gin.Engine, cfg *config.Config, db *sql.DB) {
	logger.Info("Inicializando módulos...")

	authModule := auth.NewModule(db, cfg)
	produtoModule := produto.NewModule(db)
	compraModule := compra.NewModule(db)
	vendaModule := venda.NewModule(db)
	empresaModule := empresa.NewModule(db)
	financeiroModule := financeiro.NewModule(db)
	dashboardModule := dashboard.NewModule(db)

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "API Próximo Passo está funcionando!",
		})
	})

	// Grupo de rotas da API
	api := router.Group("/api")

	logger.Info("Registrando rotas dos módulos...")
	authModule.RegisterRoutes(api, cfg)
	dashboardModule.RegisterRoutes(api, cfg)
	produtoModule.RegisterRoutes(api, cfg)
	compraModule.RegisterRoutes(api, cfg)
	vendaModule.RegisterRoutes(api, cfg)
	empresaModule.RegisterRoutes(api, cfg)
	financeiroModule.RegisterRoutes(api, cfg)

	logger.Info("Rotas configuradas com sucesso")
}
