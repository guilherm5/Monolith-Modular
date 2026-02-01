package dashboard

import (
	"fmt"

	"github.com/seu-usuario/proximo-passo/pkg/logger"
	"go.uber.org/zap"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetDashboard() (*DashboardResponse, error) {
	dashboard, err := s.repo.GetDashboard()
	if err != nil {
		logger.Error("Erro ao buscar dados do dashboard", zap.Error(err))
		return nil, fmt.Errorf("erro ao buscar dados do dashboard")
	}

	return dashboard, nil
}
