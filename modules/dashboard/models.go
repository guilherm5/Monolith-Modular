package dashboard

type DashboardResponse struct {
	TotalVendas       float64          `json:"total_vendas"`
	TotalCompras      float64          `json:"total_compras"`
	TotalDespesas     float64          `json:"total_despesas"`
	TotalReceitas     float64          `json:"total_receitas"`
	LucroBruto        float64          `json:"lucro_bruto"`
	LucroLiquido      float64          `json:"lucro_liquido"`
	CaixaInicial      float64          `json:"caixa_inicial"`
	CaixaAcumulado    float64          `json:"caixa_acumulado"`
	MediaMargemLucro  float64          `json:"media_margem_lucro"`
	QuantidadeVendas  int              `json:"quantidade_vendas"`
	QuantidadeCompras int              `json:"quantidade_compras"`
	TopProdutos       []ProdutoRanking `json:"top_produtos"`
}

type ProdutoRanking struct {
	IDProduto             int64   `json:"id_produto"`
	Nome                  string  `json:"nome"`
	Modelo                *string `json:"modelo,omitempty"`
	TotalUnidadesVendidas int     `json:"total_unidades_vendidas"`
	ReceitaTotal          float64 `json:"receita_total"`
	MargemMedia           float64 `json:"margem_media"`
}
