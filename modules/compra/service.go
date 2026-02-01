package compra

import (
	"fmt"
	"time"

	"github.com/seu-usuario/proximo-passo/pkg/logger"
	"go.uber.org/zap"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List() (*ComprasResponse, error) {
	compras, err := s.repo.List()
	if err != nil {
		logger.Error("Erro ao listar compras", zap.Error(err))
		return nil, fmt.Errorf("erro ao listar compras")
	}

	return &ComprasResponse{
		Compras: compras,
		Total:   len(compras),
	}, nil
}

func (s *Service) Create(req *CreateCompraRequest, userID int64) (*Compra, error) {
	logger.Info("Criando compra",
		zap.Int64("empresa", req.IDEmpresa),
		zap.Int64("produto", req.IDProduto),
		zap.Int("quantidade", req.Quantidade),
	)

	valorTotal := float64(req.Quantidade) * req.PrecoUnitario

	var dataCompra time.Time
	if req.DataCompra != nil {
		parsed, err := time.Parse("2006-01-02", *req.DataCompra)
		if err == nil {
			year, month, day := parsed.Date()
			dataCompra = time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
		} else {
			now := time.Now().UTC()
			year, month, day := now.Date()
			dataCompra = time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
		}
	} else {
		now := time.Now().UTC()
		year, month, day := now.Date()
		dataCompra = time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	}

	compra := &Compra{
		IDEmpresa:     req.IDEmpresa,
		IDProduto:     req.IDProduto,
		Quantidade:    req.Quantidade,
		PrecoUnitario: req.PrecoUnitario,
		ValorTotal:    valorTotal,
		DataCompra:    dataCompra,
		Observacao:    req.Observacao,
	}

	if err := s.repo.Create(compra, userID); err != nil {
		logger.Error("Erro ao criar compra", zap.Error(err))
		return nil, fmt.Errorf("erro ao criar compra")
	}

	logger.Info("Compra criada com sucesso", zap.Int64("compra_id", compra.IDCompra))
	return compra, nil
}

func (s *Service) Delete(id int64, userID int64) error {
	logger.Info("Excluindo compra", zap.Int64("compra_id", id))

	if err := s.repo.Delete(id, userID); err != nil {
		logger.Error("Erro ao excluir compra", zap.Error(err))
		return fmt.Errorf("erro ao excluir compra")
	}

	return nil
}

func (s *Service) ListByProdutoEmpresa(idProduto, idEmpresa int64) ([]Compra, error) {
	compras, err := s.repo.ListByProdutoEmpresa(idProduto, idEmpresa)
	if err != nil {
		logger.Error("Erro ao listar compras por produto",
			zap.Error(err),
			zap.Int64("produto", idProduto),
			zap.Int64("empresa", idEmpresa),
		)
		return nil, fmt.Errorf("erro ao listar compras")
	}

	return compras, nil
}
