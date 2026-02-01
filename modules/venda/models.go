package venda

import "time"

type Venda struct {
	IDVenda           int64     `json:"id_venda"`
	IDEmpresa         int64     `json:"id_empresa"`
	IDProduto         int64     `json:"id_produto"`
	IDCompra          *int64    `json:"id_compra,omitempty"`
	Quantidade        int       `json:"quantidade"`
	PrecoUnitario     float64   `json:"preco_unitario"`
	ValorTotal        float64   `json:"valor_total"`
	CustoUnitario     *float64  `json:"custo_unitario,omitempty"`
	MargemLucro       *float64  `json:"margem_lucro,omitempty"`
	DataVenda         time.Time `json:"data_venda"`
	Observacao        *string   `json:"observacao,omitempty"`
	IDUsuarioInclusao *int64    `json:"id_usuario_inclusao,omitempty"`
	DataInclusao      time.Time `json:"data_inclusao"`
	RegistroAtivo     bool      `json:"registro_ativo"`

	ProdutoNome string `json:"produto_nome,omitempty"`
	EmpresaNome string `json:"empresa_nome,omitempty"`
}

type CreateVendaRequest struct {
	IDEmpresa     int64    `json:"id_empresa" binding:"required"`
	IDProduto     int64    `json:"id_produto" binding:"required"`
	IDCompra      *int64   `json:"id_compra"`
	Quantidade    int      `json:"quantidade" binding:"required,min=1"`
	PrecoUnitario float64  `json:"preco_unitario" binding:"required,min=0"`
	CustoUnitario *float64 `json:"custo_unitario"`
	DataVenda     *string  `json:"data_venda"`
	Observacao    *string  `json:"observacao"`
}

type VendasResponse struct {
	Vendas []Venda `json:"vendas"`
	Total  int     `json:"total"`
}
