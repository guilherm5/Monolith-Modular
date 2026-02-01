package financeiro

import "time"

type DespesaReceita struct {
	IDDespesaReceita  int64     `json:"id_despesa_receita"`
	IDEmpresa         int64     `json:"id_empresa"`
	TipoMovimentacao  int64     `json:"tipo_movimentacao"`
	IDCategoria       int64     `json:"id_categoria"`
	Valor             float64   `json:"valor"`
	Descricao         string    `json:"descricao"`
	DataMovimentacao  time.Time `json:"data_movimentacao"`
	FormaPagamento    *int64    `json:"forma_pagamento,omitempty"`
	Parcelas          int       `json:"parcelas"`
	StatusPagamento   int64     `json:"status_pagamento"`
	IDUsuarioInclusao *int64    `json:"id_usuario_inclusao,omitempty"`
	DataInclusao      time.Time `json:"data_inclusao"`
	RegistroAtivo     bool      `json:"registro_ativo"`

	EmpresaNome   string `json:"empresa_nome,omitempty"`
	CategoriaNome string `json:"categoria_nome,omitempty"`
}

type CreateDespesaReceitaRequest struct {
	IDEmpresa        int64   `json:"id_empresa" binding:"required"`
	TipoMovimentacao int64   `json:"tipo_movimentacao" binding:"required,oneof=1 2"`
	IDCategoria      int64   `json:"id_categoria" binding:"required"`
	Valor            float64 `json:"valor" binding:"required,min=0"`
	Descricao        string  `json:"descricao" binding:"required"`
	DataMovimentacao *string `json:"data_movimentacao"`
	FormaPagamento   *int64  `json:"forma_pagamento"`
	Parcelas         *int    `json:"parcelas"`
	StatusPagamento  *int64  `json:"status_pagamento"`
}

type DespesasReceitasResponse struct {
	DespesasReceitas []DespesaReceita `json:"despesas_receitas"`
	Total            int              `json:"total"`
}

type CategoriaFinanceira struct {
	IDCategoria int64  `json:"id_categoria"`
	Nome        string `json:"nome"`
	Descricao   string `json:"descricao"`
}

type CategoriasFinanceirasResponse struct {
	Categorias []CategoriaFinanceira `json:"categorias"`
	Total      int                   `json:"total"`
}
