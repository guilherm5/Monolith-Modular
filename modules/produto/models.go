package produto

import "time"

type Produto struct {
	IDProduto          int64      `json:"id_produto"`
	Nome               string     `json:"nome"`
	IDCategoria        int64      `json:"id_categoria"`
	Descricao          *string    `json:"descricao,omitempty"`
	CodigoBarras       *string    `json:"codigo_barras,omitempty"`
	Modelo             *string    `json:"modelo,omitempty"`
	IDUsuarioInclusao  *int64     `json:"id_usuario_inclusao,omitempty"`
	IDUsuarioAlteracao *int64     `json:"id_usuario_alteracao,omitempty"`
	IDUsuarioExclusao  *int64     `json:"id_usuario_exclusao,omitempty"`
	DataInclusao       time.Time  `json:"data_inclusao"`
	DataAlteracao      time.Time  `json:"data_alteracao"`
	DataExclusao       *time.Time `json:"data_exclusao,omitempty"`
	RegistroAtivo      bool       `json:"registro_ativo"`

	CategoriaNome string `json:"categoria_nome,omitempty"`
}

type Categoria struct {
	IDCategoria        int64      `json:"id_categoria"`
	Nome               string     `json:"nome"`
	Descricao          *string    `json:"descricao,omitempty"`
	TipoCategoria      int64      `json:"tipo_categoria"` // 2 = Produto
	IDUsuarioInclusao  *int64     `json:"id_usuario_inclusao,omitempty"`
	IDUsuarioAlteracao *int64     `json:"id_usuario_alteracao,omitempty"`
	IDUsuarioExclusao  *int64     `json:"id_usuario_exclusao,omitempty"`
	DataInclusao       time.Time  `json:"data_inclusao"`
	DataAlteracao      time.Time  `json:"data_alteracao"`
	DataExclusao       *time.Time `json:"data_exclusao,omitempty"`
	RegistroAtivo      bool       `json:"registro_ativo"`
}

type CreateProdutoRequest struct {
	Nome         string  `json:"nome" binding:"required"`
	IDCategoria  int64   `json:"id_categoria" binding:"required"`
	Descricao    *string `json:"descricao"`
	CodigoBarras *string `json:"codigo_barras"`
	Modelo       *string `json:"modelo"`
}

type UpdateProdutoRequest struct {
	Nome         *string `json:"nome"`
	IDCategoria  *int64  `json:"id_categoria"`
	Descricao    *string `json:"descricao"`
	CodigoBarras *string `json:"codigo_barras"`
	Modelo       *string `json:"modelo"`
}

type CreateCategoriaRequest struct {
	Nome          string  `json:"nome" binding:"required"`
	Descricao     *string `json:"descricao"`
	TipoCategoria *int64  `json:"tipo_categoria"`
}

type UpdateCategoriaRequest struct {
	Nome      *string `json:"nome"`
	Descricao *string `json:"descricao"`
}

type ProdutosResponse struct {
	Produtos []Produto `json:"produtos"`
	Total    int       `json:"total"`
}

type CategoriasResponse struct {
	Categorias []Categoria `json:"categorias"`
	Total      int         `json:"total"`
}
