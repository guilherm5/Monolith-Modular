package empresa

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

func (s *Service) List(userID int64) (*EmpresasResponse, error) {
	empresas, err := s.repo.List(userID)
	if err != nil {
		logger.Error("Erro ao listar empresas", zap.Error(err), zap.Int64("user_id", userID))
		return nil, fmt.Errorf("erro ao listar empresas")
	}

	return &EmpresasResponse{
		Empresas: empresas,
		Total:    len(empresas),
	}, nil
}

func (s *Service) Create(req *CreateEmpresaRequest, userID int64) (*Empresa, error) {
	logger.Info("Criando empresa",
		zap.String("nome", req.NomeFantasia),
		zap.Int64("user_id", userID),
	)

	empresa := &Empresa{
		NomeFantasia:   req.NomeFantasia,
		RazaoSocial:    req.RazaoSocial,
		CNPJ:           req.CNPJ,
		PessoaNome:     req.Nome,
		PessoaEmail:    req.Email,
		PessoaTelefone: req.Telefone,
	}

	if err := s.repo.Create(empresa, userID); err != nil {
		logger.Error("Erro ao criar empresa", zap.Error(err))
		return nil, fmt.Errorf("erro ao criar empresa")
	}

	logger.Info("Empresa criada com sucesso",
		zap.Int64("empresa_id", empresa.IDEmpresa),
		zap.String("nome", empresa.NomeFantasia),
	)

	return empresa, nil
}

func (s *Service) Delete(id int64, userID int64) error {
	logger.Info("Excluindo empresa", zap.Int64("empresa_id", id))

	if err := s.repo.Delete(id, userID); err != nil {
		logger.Error("Erro ao excluir empresa", zap.Error(err))
		return fmt.Errorf("erro ao excluir empresa")
	}

	return nil
}

func (s *Service) GetConfiguracao(idEmpresa int64) (*ConfiguracaoEmpresa, error) {
	cfg, err := s.repo.GetConfiguracao(idEmpresa)
	if err != nil {
		logger.Error("Erro ao buscar configuração", zap.Error(err), zap.Int64("empresa_id", idEmpresa))
		return nil, fmt.Errorf("erro ao buscar configuração")
	}

	return cfg, nil
}

func (s *Service) SaveConfiguracao(req *UpdateConfiguracaoRequest, userID int64) (*ConfiguracaoEmpresa, error) {
	cfg := &ConfiguracaoEmpresa{
		IDEmpresa:    req.IDEmpresa,
		MargemMinima: req.MargemMinima,
		MargemMaxima: req.MargemMaxima,
		CaixaInicial: req.CaixaInicial,
	}

	if err := s.repo.SaveConfiguracao(cfg, userID); err != nil {
		logger.Error("Erro ao salvar configuração", zap.Error(err))
		return nil, fmt.Errorf("erro ao salvar configuração")
	}

	return cfg, nil
}
