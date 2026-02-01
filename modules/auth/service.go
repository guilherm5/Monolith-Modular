package auth

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/seu-usuario/proximo-passo/pkg/config"
	"github.com/seu-usuario/proximo-passo/pkg/logger"
	"github.com/seu-usuario/proximo-passo/pkg/utils"
	"go.uber.org/zap"
)

type Service struct {
	repo   *Repository
	config *config.Config
}

func NewService(repo *Repository, cfg *config.Config) *Service {
	return &Service{
		repo:   repo,
		config: cfg,
	}
}

func (s *Service) Login(email, senha string) (*LoginResponse, error) {
	logger.Debug("Tentativa de login", zap.String("email", email))

	usuario, err := s.repo.FindByEmail(email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			logger.Warn("Tentativa de login com email não encontrado", zap.String("email", email))
			return nil, fmt.Errorf("email ou senha inválidos")
		}
		logger.Error("Erro ao buscar usuário no banco",
			zap.Error(err),
			zap.String("email", email),
		)
		return nil, fmt.Errorf("erro ao processar login")
	}

	if !utils.CheckPassword(senha, usuario.Senha) {
		logger.Warn("Tentativa de login com senha incorreta",
			zap.String("email", email),
			zap.Int64("user_id", usuario.IDUsuario),
		)
		return nil, fmt.Errorf("email ou senha inválidos")
	}

	token, err := utils.GenerateToken(
		usuario.IDUsuario,
		usuario.Email,
		s.config.JWT.Secret,
		s.config.JWT.ExpirationHours,
	)
	if err != nil {
		logger.Error("Erro ao gerar token JWT",
			zap.Error(err),
			zap.Int64("user_id", usuario.IDUsuario),
		)
		return nil, fmt.Errorf("erro ao gerar token de autenticação")
	}

	logger.Info("Login realizado com sucesso",
		zap.Int64("user_id", usuario.IDUsuario),
		zap.String("email", usuario.Email),
	)

	return &LoginResponse{
		Login: &LoginData{
			Token: token,
		},
	}, nil
}

func (s *Service) GetUserByID(userID int64) (*Usuario, error) {
	usuario, err := s.repo.FindByID(userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			logger.Warn("Usuário não encontrado", zap.Int64("user_id", userID))
			return nil, fmt.Errorf("usuário não encontrado")
		}
		logger.Error("Erro ao buscar usuário no banco",
			zap.Error(err),
			zap.Int64("user_id", userID),
		)
		return nil, fmt.Errorf("erro ao buscar usuário")
	}

	usuario.Senha = ""

	return usuario, nil
}

func (s *Service) GetUserModules(userID int64) (*ModulosResponse, error) {
	modulos, err := s.repo.GetUserModules(userID)
	if err != nil {
		logger.Error("Erro ao buscar módulos do usuário",
			zap.Error(err),
			zap.Int64("user_id", userID),
		)
		return nil, fmt.Errorf("erro ao buscar módulos")
	}

	logger.Debug("Módulos do usuário carregados",
		zap.Int64("user_id", userID),
		zap.Int("quantidade", len(modulos)),
	)

	return &ModulosResponse{
		Modulos: modulos,
	}, nil
}

func (s *Service) GetUserEmpresas(userID int64) (*EmpresasResponse, error) {
	empresas, err := s.repo.GetUserEmpresas(userID)
	if err != nil {
		logger.Error("Erro ao buscar empresas do usuário",
			zap.Error(err),
			zap.Int64("user_id", userID),
		)
		return nil, fmt.Errorf("erro ao buscar empresas")
	}

	logger.Debug("Empresas do usuário carregadas",
		zap.Int64("user_id", userID),
		zap.Int("quantidade", len(empresas)),
	)

	return &EmpresasResponse{
		Empresas: empresas,
	}, nil
}
