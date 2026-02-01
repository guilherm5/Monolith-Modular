package financeiro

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

func (s *Service) List() (*DespesasReceitasResponse, error) {
	despesasReceitas, err := s.repo.List()
	if err != nil {
		logger.Error("Erro ao listar despesas/receitas", zap.Error(err))
		return nil, fmt.Errorf("erro ao listar despesas/receitas")
	}

	return &DespesasReceitasResponse{
		DespesasReceitas: despesasReceitas,
		Total:            len(despesasReceitas),
	}, nil
}

func (s *Service) Create(req *CreateDespesaReceitaRequest, userID int64) (*DespesaReceita, error) {
	logger.Info("Criando despesa/receita",
		zap.Int64("empresa", req.IDEmpresa),
		zap.Int64("tipo", req.TipoMovimentacao),
		zap.Float64("valor", req.Valor),
	)

	var dataMovimentacao time.Time
	if req.DataMovimentacao != nil {
		parsed, err := time.Parse("2006-01-02", *req.DataMovimentacao)
		if err == nil {
			year, month, day := parsed.Date()
			dataMovimentacao = time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
		} else {
			now := time.Now().UTC()
			year, month, day := now.Date()
			dataMovimentacao = time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
		}
	} else {
		now := time.Now().UTC()
		year, month, day := now.Date()
		dataMovimentacao = time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	}

	parcelas := 1
	if req.Parcelas != nil && *req.Parcelas > 0 {
		parcelas = *req.Parcelas
	}

	statusPagamento := int64(1)
	if req.StatusPagamento != nil && *req.StatusPagamento > 0 {
		statusPagamento = *req.StatusPagamento
	}

	despesaReceita := &DespesaReceita{
		IDEmpresa:        req.IDEmpresa,
		TipoMovimentacao: req.TipoMovimentacao,
		IDCategoria:      req.IDCategoria,
		Valor:            req.Valor,
		Descricao:        req.Descricao,
		DataMovimentacao: dataMovimentacao,
		FormaPagamento:   req.FormaPagamento,
		Parcelas:         parcelas,
		StatusPagamento:  statusPagamento,
	}

	if err := s.repo.Create(despesaReceita, userID); err != nil {
		logger.Error("Erro ao criar despesa/receita", zap.Error(err))
		return nil, fmt.Errorf("erro ao criar despesa/receita")
	}

	logger.Info("Despesa/receita criada com sucesso",
		zap.Int64("id", despesaReceita.IDDespesaReceita),
	)

	return despesaReceita, nil
}

func (s *Service) Delete(id int64, userID int64) error {
	logger.Info("Excluindo despesa/receita", zap.Int64("id", id))

	if err := s.repo.Delete(id, userID); err != nil {
		logger.Error("Erro ao excluir despesa/receita", zap.Error(err))
		return fmt.Errorf("erro ao excluir despesa/receita")
	}

	return nil
}

func (s *Service) ListCategoriasFinanceiras() (*CategoriasFinanceirasResponse, error) {
	categorias, err := s.repo.ListCategoriasFinanceiras()
	if err != nil {
		logger.Error("Erro ao listar categorias financeiras", zap.Error(err))
		return nil, fmt.Errorf("erro ao listar categorias financeiras")
	}

	return &CategoriasFinanceirasResponse{
		Categorias: categorias,
		Total:      len(categorias),
	}, nil
}
