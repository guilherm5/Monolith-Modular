package compra

import "database/sql"

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) List() ([]Compra, error) {
	query := `
		SELECT 
			c.id_compra, c.id_empresa, c.id_produto, c.quantidade,
			c.preco_unitario, c.valor_total, c.data_compra, c.observacao,
			c.data_inclusao, c.registro_ativo,
			p.nome as produto_nome,
			e.nome_fantasia as empresa_nome
		FROM sis_compra c
		JOIN sis_produto p ON p.id_produto = c.id_produto
		JOIN sis_empresa e ON e.id_empresa = c.id_empresa
		WHERE c.registro_ativo = TRUE
		ORDER BY c.data_compra DESC
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var compras []Compra
	for rows.Next() {
		var c Compra
		err := rows.Scan(
			&c.IDCompra, &c.IDEmpresa, &c.IDProduto, &c.Quantidade,
			&c.PrecoUnitario, &c.ValorTotal, &c.DataCompra, &c.Observacao,
			&c.DataInclusao, &c.RegistroAtivo,
			&c.ProdutoNome, &c.EmpresaNome,
		)
		if err != nil {
			return nil, err
		}
		compras = append(compras, c)
	}

	return compras, nil
}

func (r *Repository) ListByProdutoEmpresa(idProduto, idEmpresa int64) ([]Compra, error) {
	query := `
		SELECT 
			c.id_compra, c.id_empresa, c.id_produto, c.quantidade,
			c.preco_unitario, c.valor_total, c.data_compra,
			p.nome as produto_nome
		FROM sis_compra c
		JOIN sis_produto p ON p.id_produto = c.id_produto
		WHERE c.id_produto = $1
		  AND c.id_empresa = $2
		  AND c.registro_ativo = TRUE
		ORDER BY c.data_compra ASC
	`

	rows, err := r.db.Query(query, idProduto, idEmpresa)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var compras []Compra
	for rows.Next() {
		var c Compra
		err := rows.Scan(
			&c.IDCompra, &c.IDEmpresa, &c.IDProduto, &c.Quantidade,
			&c.PrecoUnitario, &c.ValorTotal, &c.DataCompra,
			&c.ProdutoNome,
		)
		if err != nil {
			return nil, err
		}
		compras = append(compras, c)
	}

	return compras, nil
}

func (r *Repository) Create(c *Compra, userID int64) error {
	query := `
		INSERT INTO sis_compra (
			id_empresa, id_produto, quantidade, preco_unitario, valor_total,
			data_compra, observacao, id_usuario_inclusao
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id_compra, data_inclusao
	`

	return r.db.QueryRow(
		query, c.IDEmpresa, c.IDProduto, c.Quantidade, c.PrecoUnitario, c.ValorTotal,
		c.DataCompra, c.Observacao, userID,
	).Scan(&c.IDCompra, &c.DataInclusao)
}

func (r *Repository) Delete(id int64, userID int64) error {
	query := `
		UPDATE sis_compra
		SET registro_ativo = FALSE,
		    id_usuario_exclusao = $1,
		    data_exclusao = NOW()
		WHERE id_compra = $2
	`

	_, err := r.db.Exec(query, userID, id)
	return err
}
