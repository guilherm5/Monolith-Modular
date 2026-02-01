package main

import (
	"fmt"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/seu-usuario/proximo-passo/pkg/config"
	"github.com/seu-usuario/proximo-passo/pkg/database"
	"github.com/seu-usuario/proximo-passo/pkg/logger"
	"github.com/seu-usuario/proximo-passo/pkg/middleware"
	"github.com/seu-usuario/proximo-passo/routes"
	"go.uber.org/zap"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Erro ao carregar configurações: %v\n", err)
		return
	}

	if err := logger.Initialize(cfg.Server.GinMode); err != nil {
		fmt.Printf("Erro ao inicializar logger: %v\n", err)
		return
	}
	defer logger.Sync()

	logger.Info("Iniciando aplicação Próximo Passo",
		zap.String("mode", cfg.Server.GinMode),
		zap.String("port", cfg.Server.Port),
	)

	if err := database.Connect(cfg.Database.GetDSN()); err != nil {
		logger.Fatal("Erro ao conectar ao banco", zap.Error(err))
	}
	defer database.Close()

	gin.SetMode(cfg.Server.GinMode)
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.Logger())

	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000", "http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	logger.Info("Middlewares configurados")

	routes.Setup(router, cfg, database.GetDB())

	addr := fmt.Sprintf(":%s", cfg.Server.Port)

	logger.Info("🎯 Servidor pronto para receber requisições",
		zap.String("url", "http://localhost"+addr),
		zap.String("health_check", "http://localhost"+addr+"/health"),
	)

	if err := router.Run(addr); err != nil {
		logger.Fatal("Erro ao iniciar servidor", zap.Error(err))
	}
}
