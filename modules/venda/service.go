package venda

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

func (s *Service) List() (*VendasResponse, error) {
	vendas, err := s.repo.List()
	if err != nil {
		logger.Error("Erro ao listar vendas", zap.Error(err))
		return nil, fmt.Errorf("erro ao listar vendas")
	}

	return &VendasResponse{
		Vendas: vendas,
		Total:  len(vendas),
	}, nil
}

func (s *Service) Create(req *CreateVendaRequest, userID int64) (*Venda, error) {
	logger.Info("Criando venda",
		zap.Int64("empresa", req.IDEmpresa),
		zap.Int64("produto", req.IDProduto),
		zap.Int("quantidade", req.Quantidade),
	)

	valorTotal := float64(req.Quantidade) * req.PrecoUnitario

	var dataVenda time.Time
	if req.DataVenda != nil {
		parsed, err := time.Parse("2006-01-02", *req.DataVenda)
		if err == nil {
			year, month, day := parsed.Date()
			dataVenda = time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
		} else {
			now := time.Now().UTC()
			year, month, day := now.Date()
			dataVenda = time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
		}
	} else {
		now := time.Now().UTC()
		year, month, day := now.Date()
		dataVenda = time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	}

	var custoUnitario *float64
	var margemLucro *float64

	if req.IDCompra != nil {
		custo, err := s.repo.GetCustoFromCompra(*req.IDCompra)
		if err == nil {
			custoUnitario = &custo
			if custo == 0 {
				margem := 100.0
				margemLucro = &margem
			} else {
				margem := ((req.PrecoUnitario - custo) / custo) * 100
				margemLucro = &margem
			}
		}
	} else if req.CustoUnitario != nil {
		custoUnitario = req.CustoUnitario
		if *req.CustoUnitario == 0 {
			margem := 100.0
			margemLucro = &margem
		} else {
			margem := ((req.PrecoUnitario - *req.CustoUnitario) / *req.CustoUnitario) * 100
			margemLucro = &margem
		}
	}

	venda := &Venda{
		IDEmpresa:     req.IDEmpresa,
		IDProduto:     req.IDProduto,
		IDCompra:      req.IDCompra,
		Quantidade:    req.Quantidade,
		PrecoUnitario: req.PrecoUnitario,
		ValorTotal:    valorTotal,
		CustoUnitario: custoUnitario,
		MargemLucro:   margemLucro,
		DataVenda:     dataVenda,
		Observacao:    req.Observacao,
	}

	if err := s.repo.Create(venda, userID); err != nil {
		logger.Error("Erro ao criar venda", zap.Error(err))
		return nil, fmt.Errorf("erro ao criar venda")
	}

	logger.Info("Venda criada com sucesso",
		zap.Int64("venda_id", venda.IDVenda),
		zap.Float64p("margem", margemLucro),
	)

	return venda, nil
}

func (s *Service) Delete(id int64, userID int64) error {
	logger.Info("Excluindo venda", zap.Int64("venda_id", id))

	if err := s.repo.Delete(id, userID); err != nil {
		logger.Error("Erro ao excluir venda", zap.Error(err))
		return fmt.Errorf("erro ao excluir venda")
	}

	return nil
}
