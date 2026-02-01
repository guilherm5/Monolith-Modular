package financeiro

import (
	"database/sql"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) List() ([]DespesaReceita, error) {
	query := `
		SELECT 
			dr.id_despesa_receita, dr.id_empresa, dr.tipo_movimentacao, dr.id_categoria,
			dr.valor, dr.descricao, dr.data_movimentacao, dr.forma_pagamento,
			dr.parcelas, dr.status_pagamento, dr.data_inclusao, dr.registro_ativo,
			e.nome_fantasia as empresa_nome,
			c.nome as categoria_nome
		FROM sis_despesa_receita dr
		JOIN sis_empresa e ON e.id_empresa = dr.id_empresa
		JOIN sis_categoria c ON c.id_categoria = dr.id_categoria
		WHERE dr.registro_ativo = TRUE
		ORDER BY dr.data_movimentacao DESC, dr.id_despesa_receita DESC
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var despesasReceitas []DespesaReceita
	for rows.Next() {
		var dr DespesaReceita
		err := rows.Scan(
			&dr.IDDespesaReceita, &dr.IDEmpresa, &dr.TipoMovimentacao, &dr.IDCategoria,
			&dr.Valor, &dr.Descricao, &dr.DataMovimentacao, &dr.FormaPagamento,
			&dr.Parcelas, &dr.StatusPagamento, &dr.DataInclusao, &dr.RegistroAtivo,
			&dr.EmpresaNome, &dr.CategoriaNome,
		)
		if err != nil {
			return nil, err
		}
		despesasReceitas = append(despesasReceitas, dr)
	}

	return despesasReceitas, nil
}

func (r *Repository) Create(dr *DespesaReceita, userID int64) error {
	parcelas := 1
	if dr.Parcelas > 0 {
		parcelas = dr.Parcelas
	}

	statusPagamento := int64(1)
	if dr.StatusPagamento > 0 {
		statusPagamento = dr.StatusPagamento
	}

	query := `
		INSERT INTO sis_despesa_receita (
			id_empresa, tipo_movimentacao, id_categoria, valor, descricao,
			data_movimentacao, forma_pagamento, parcelas, status_pagamento,
			id_usuario_inclusao
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id_despesa_receita, data_inclusao
	`

	return r.db.QueryRow(
		query, dr.IDEmpresa, dr.TipoMovimentacao, dr.IDCategoria, dr.Valor, dr.Descricao,
		dr.DataMovimentacao, dr.FormaPagamento, parcelas, statusPagamento, userID,
	).Scan(&dr.IDDespesaReceita, &dr.DataInclusao)
}

func (r *Repository) Delete(id int64, userID int64) error {
	query := `
		UPDATE sis_despesa_receita
		SET registro_ativo = FALSE,
		    id_usuario_exclusao = $1,
		    data_exclusao = NOW()
		WHERE id_despesa_receita = $2
	`

	_, err := r.db.Exec(query, userID, id)
	return err
}

func (r *Repository) ListCategoriasFinanceiras() ([]CategoriaFinanceira, error) {
	query := `
		SELECT 
			id_categoria, nome, descricao
		FROM sis_categoria
		WHERE tipo_categoria = 3 AND registro_ativo = TRUE
		ORDER BY nome
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categorias []CategoriaFinanceira
	for rows.Next() {
		var c CategoriaFinanceira
		err := rows.Scan(&c.IDCategoria, &c.Nome, &c.Descricao)
		if err != nil {
			return nil, err
		}
		categorias = append(categorias, c)
	}

	return categorias, nil
}
