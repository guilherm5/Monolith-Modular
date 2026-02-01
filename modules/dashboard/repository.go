package dashboard

import "database/sql"

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetDashboard() (*DashboardResponse, error) {
	query := `
		<query para calcular os valores do dashboard>
	`

	var resp DashboardResponse
	err := r.db.QueryRow(query).Scan(
		&resp.TotalVendas,
		&resp.QuantidadeVendas,
		&resp.TotalCompras,
		&resp.QuantidadeCompras,
		&resp.TotalDespesas,
		&resp.TotalReceitas,
		&resp.LucroBruto,
		&resp.LucroLiquido,
		&resp.CaixaInicial,
		&resp.CaixaAcumulado,
		&resp.MediaMargemLucro,
	)

	if err != nil {
		return nil, err
	}

	topProdutos, err := r.GetTopProdutos(3)
	if err != nil {
		resp.TopProdutos = []ProdutoRanking{}
	} else {
		resp.TopProdutos = topProdutos
	}

	return &resp, nil
}

func (r *Repository) GetTopProdutos(limit int) ([]ProdutoRanking, error) {
	query := `
		SELECT 
			p.id_produto,
			p.nome,
			p.modelo,
			SUM(v.quantidade) as total_unidades_vendidas,
			SUM(v.valor_total) as receita_total,
			AVG(v.margem_lucro) as margem_media
		FROM sis_venda v
		JOIN sis_produto p ON p.id_produto = v.id_produto
		WHERE v.registro_ativo = TRUE
		  AND p.registro_ativo = TRUE
		GROUP BY p.id_produto, p.nome, p.modelo
		ORDER BY total_unidades_vendidas DESC
		LIMIT $1
	`

	rows, err := r.db.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var produtos []ProdutoRanking
	for rows.Next() {
		var p ProdutoRanking
		err := rows.Scan(
			&p.IDProduto,
			&p.Nome,
			&p.Modelo,
			&p.TotalUnidadesVendidas,
			&p.ReceitaTotal,
			&p.MargemMedia,
		)
		if err != nil {
			return nil, err
		}
		produtos = append(produtos, p)
	}

	return produtos, nil
}
