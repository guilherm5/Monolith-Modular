package compra

import "time"

type Compra struct {
	IDCompra          int64     `json:"id_compra"`
	IDEmpresa         int64     `json:"id_empresa"`
	IDProduto         int64     `json:"id_produto"`
	Quantidade        int       `json:"quantidade"`
	PrecoUnitario     float64   `json:"preco_unitario"`
	ValorTotal        float64   `json:"valor_total"`
	DataCompra        time.Time `json:"data_compra"`
	Observacao        *string   `json:"observacao,omitempty"`
	IDUsuarioInclusao *int64    `json:"id_usuario_inclusao,omitempty"`
	DataInclusao      time.Time `json:"data_inclusao"`
	RegistroAtivo     bool      `json:"registro_ativo"`

	ProdutoNome string `json:"produto_nome,omitempty"`
	EmpresaNome string `json:"empresa_nome,omitempty"`
}

type CreateCompraRequest struct {
	IDEmpresa     int64   `json:"id_empresa" binding:"required"`
	IDProduto     int64   `json:"id_produto" binding:"required"`
	Quantidade    int     `json:"quantidade" binding:"required,min=1"`
	PrecoUnitario float64 `json:"preco_unitario" binding:"required,min=0"`
	DataCompra    *string `json:"data_compra"`
	Observacao    *string `json:"observacao"`
}

type ComprasResponse struct {
	Compras []Compra `json:"compras"`
	Total   int      `json:"total"`
}
