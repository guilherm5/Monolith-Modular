package venda

import "database/sql"

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) List() ([]Venda, error) {
	query := `
		SELECT 
			v.id_venda, v.id_empresa, v.id_produto, v.id_compra, v.quantidade,
			v.preco_unitario, v.valor_total, v.custo_unitario, v.margem_lucro,
			v.data_venda, v.observacao, v.data_inclusao, v.registro_ativo,
			p.nome as produto_nome,
			e.nome_fantasia as empresa_nome
		FROM sis_venda v
		JOIN sis_produto p ON p.id_produto = v.id_produto
		JOIN sis_empresa e ON e.id_empresa = v.id_empresa
		WHERE v.registro_ativo = TRUE
		ORDER BY v.data_venda DESC
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var vendas []Venda
	for rows.Next() {
		var v Venda
		err := rows.Scan(
			&v.IDVenda, &v.IDEmpresa, &v.IDProduto, &v.IDCompra, &v.Quantidade,
			&v.PrecoUnitario, &v.ValorTotal, &v.CustoUnitario, &v.MargemLucro,
			&v.DataVenda, &v.Observacao, &v.DataInclusao, &v.RegistroAtivo,
			&v.ProdutoNome, &v.EmpresaNome,
		)
		if err != nil {
			return nil, err
		}
		vendas = append(vendas, v)
	}

	return vendas, nil
}

func (r *Repository) Create(v *Venda, userID int64) error {
	query := `
		INSERT INTO sis_venda (
			id_empresa, id_produto, id_compra, quantidade, preco_unitario, valor_total,
			custo_unitario, margem_lucro, data_venda, observacao, id_usuario_inclusao
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id_venda, data_inclusao
	`

	return r.db.QueryRow(
		query, v.IDEmpresa, v.IDProduto, v.IDCompra, v.Quantidade, v.PrecoUnitario, v.ValorTotal,
		v.CustoUnitario, v.MargemLucro, v.DataVenda, v.Observacao, userID,
	).Scan(&v.IDVenda, &v.DataInclusao)
}

func (r *Repository) GetCustoFromCompra(idCompra int64) (float64, error) {
	var custo float64
	query := `SELECT preco_unitario FROM sis_compra WHERE id_compra = $1`
	err := r.db.QueryRow(query, idCompra).Scan(&custo)
	return custo, err
}

func (r *Repository) Delete(id int64, userID int64) error {
	query := `
		UPDATE sis_venda
		SET registro_ativo = FALSE,
		    id_usuario_exclusao = $1,
		    data_exclusao = NOW()
		WHERE id_venda = $2
	`

	_, err := r.db.Exec(query, userID, id)
	return err
}
