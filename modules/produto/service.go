package produto

import (
	"database/sql"
	"errors"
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

func (s *Service) List() (*ProdutosResponse, error) {
	produtos, err := s.repo.List()
	if err != nil {
		logger.Error("Erro ao listar produtos", zap.Error(err))
		return nil, fmt.Errorf("erro ao listar produtos")
	}

	logger.Debug("Produtos listados", zap.Int("quantidade", len(produtos)))

	return &ProdutosResponse{
		Produtos: produtos,
		Total:    len(produtos),
	}, nil
}

func (s *Service) Create(req *CreateProdutoRequest, userID int64) (*Produto, error) {
	logger.Info("Criando produto",
		zap.String("nome", req.Nome),
		zap.Int64("categoria", req.IDCategoria),
		zap.Int64("user_id", userID),
	)

	produto := &Produto{
		Nome:         req.Nome,
		IDCategoria:  req.IDCategoria,
		Descricao:    req.Descricao,
		CodigoBarras: req.CodigoBarras,
		Modelo:       req.Modelo,
	}

	if err := s.repo.Create(produto, userID); err != nil {
		logger.Error("Erro ao criar produto",
			zap.Error(err),
			zap.String("nome", req.Nome),
		)
		return nil, fmt.Errorf("erro ao criar produto")
	}

	logger.Info("Produto criado com sucesso",
		zap.Int64("produto_id", produto.IDProduto),
		zap.String("nome", produto.Nome),
	)

	return produto, nil
}

func (s *Service) GetByID(id int64) (*Produto, error) {
	produto, err := s.repo.GetByID(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			logger.Warn("Produto não encontrado", zap.Int64("produto_id", id))
			return nil, fmt.Errorf("produto não encontrado")
		}
		logger.Error("Erro ao buscar produto", zap.Error(err), zap.Int64("produto_id", id))
		return nil, fmt.Errorf("erro ao buscar produto")
	}

	return produto, nil
}

func (s *Service) Update(id int64, req *UpdateProdutoRequest, userID int64) (*Produto, error) {
	logger.Info("Atualizando produto", zap.Int64("produto_id", id), zap.Int64("user_id", userID))

	produto := &Produto{
		Nome:         ptrToString(req.Nome),
		IDCategoria:  ptrToInt64(req.IDCategoria),
		Descricao:    req.Descricao,
		CodigoBarras: req.CodigoBarras,
		Modelo:       req.Modelo,
	}

	if err := s.repo.Update(id, produto, userID); err != nil {
		logger.Error("Erro ao atualizar produto", zap.Error(err), zap.Int64("produto_id", id))
		return nil, fmt.Errorf("erro ao atualizar produto")
	}

	return s.GetByID(id)
}

func (s *Service) Delete(id int64, userID int64) error {
	logger.Info("Excluindo produto", zap.Int64("produto_id", id), zap.Int64("user_id", userID))

	if err := s.repo.Delete(id, userID); err != nil {
		logger.Error("Erro ao excluir produto", zap.Error(err), zap.Int64("produto_id", id))
		return fmt.Errorf("erro ao excluir produto")
	}

	logger.Info("Produto excluído com sucesso", zap.Int64("produto_id", id))
	return nil
}

func (s *Service) ListCategories() (*CategoriasResponse, error) {
	categorias, err := s.repo.ListCategories()
	if err != nil {
		logger.Error("Erro ao listar categorias", zap.Error(err))
		return nil, fmt.Errorf("erro ao listar categorias")
	}

	return &CategoriasResponse{
		Categorias: categorias,
		Total:      len(categorias),
	}, nil
}

func (s *Service) CreateCategory(req *CreateCategoriaRequest, userID int64) (*Categoria, error) {
	logger.Info("Criando categoria", zap.String("nome", req.Nome), zap.Int64("user_id", userID))

	tipoCategoria := int64(2)
	if req.TipoCategoria != nil && *req.TipoCategoria >= 1 && *req.TipoCategoria <= 3 {
		tipoCategoria = *req.TipoCategoria
	}

	categoria := &Categoria{
		Nome:          req.Nome,
		Descricao:     req.Descricao,
		TipoCategoria: tipoCategoria,
	}

	if err := s.repo.CreateCategory(categoria, userID); err != nil {
		logger.Error("Erro ao criar categoria", zap.Error(err), zap.String("nome", req.Nome))
		return nil, fmt.Errorf("erro ao criar categoria")
	}

	logger.Info("Categoria criada com sucesso", zap.Int64("categoria_id", categoria.IDCategoria))
	return categoria, nil
}

func (s *Service) DeleteCategory(id int64, userID int64) error {
	logger.Info("Excluindo categoria", zap.Int64("categoria_id", id), zap.Int64("user_id", userID))

	if err := s.repo.DeleteCategory(id, userID); err != nil {
		logger.Error("Erro ao excluir categoria", zap.Error(err), zap.Int64("categoria_id", id))
		return fmt.Errorf("erro ao excluir categoria")
	}

	logger.Info("Categoria excluída com sucesso", zap.Int64("categoria_id", id))
	return nil
}

func ptrToString(s *string) string {
	if s != nil {
		return *s
	}
	return ""
}

func ptrToInt64(i *int64) int64 {
	if i != nil {
		return *i
	}
	return 0
}
