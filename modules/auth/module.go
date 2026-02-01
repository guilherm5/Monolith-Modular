package auth

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	"github.com/seu-usuario/proximo-passo/pkg/config"
)

type Module struct {
	Handler *Handler
	Service *Service
	Repo    *Repository
}

func NewModule(db *sql.DB, cfg *config.Config) *Module {
	repo := NewRepository(db)
	service := NewService(repo, cfg)
	handler := NewHandler(service)

	return &Module{
		Handler: handler,
		Service: service,
		Repo:    repo,
	}
}

func (m *Module) RegisterRoutes(router *gin.RouterGroup, cfg *config.Config) {
	RegisterRoutes(router, m.Handler, cfg)
}
