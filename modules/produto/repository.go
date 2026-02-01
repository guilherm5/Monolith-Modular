package produto

import "database/sql"

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) List() ([]Produto, error) {
	query := `
		SELECT 
			p.id_produto, p.nome, p.id_categoria, p.descricao,
			p.codigo_barras, p.modelo, p.data_inclusao, p.data_alteracao,
			p.registro_ativo,
			c.nome as categoria_nome
		FROM sis_produto p
		LEFT JOIN sis_categoria c ON c.id_categoria = p.id_categoria
		WHERE p.registro_ativo = TRUE
		ORDER BY p.nome
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var produtos []Produto
	for rows.Next() {
		var p Produto
		err := rows.Scan(
			&p.IDProduto, &p.Nome, &p.IDCategoria, &p.Descricao,
			&p.CodigoBarras, &p.Modelo, &p.DataInclusao, &p.DataAlteracao,
			&p.RegistroAtivo, &p.CategoriaNome,
		)
		if err != nil {
			return nil, err
		}
		produtos = append(produtos, p)
	}

	return produtos, nil
}

func (r *Repository) Create(p *Produto, userID int64) error {
	query := `
		INSERT INTO sis_produto (nome, id_categoria, descricao, codigo_barras, modelo, id_usuario_inclusao)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id_produto, data_inclusao, data_alteracao
	`

	return r.db.QueryRow(
		query, p.Nome, p.IDCategoria, p.Descricao, p.CodigoBarras, p.Modelo, userID,
	).Scan(&p.IDProduto, &p.DataInclusao, &p.DataAlteracao)
}

func (r *Repository) GetByID(id int64) (*Produto, error) {
	query := `
		SELECT 
			p.id_produto, p.nome, p.id_categoria, p.descricao,
			p.codigo_barras, p.modelo, p.data_inclusao, p.data_alteracao,
			p.registro_ativo,
			c.nome as categoria_nome
		FROM sis_produto p
		LEFT JOIN sis_categoria c ON c.id_categoria = p.id_categoria
		WHERE p.id_produto = $1 AND p.registro_ativo = TRUE
	`

	var p Produto
	err := r.db.QueryRow(query, id).Scan(
		&p.IDProduto, &p.Nome, &p.IDCategoria, &p.Descricao,
		&p.CodigoBarras, &p.Modelo, &p.DataInclusao, &p.DataAlteracao,
		&p.RegistroAtivo, &p.CategoriaNome,
	)

	if err != nil {
		return nil, err
	}

	return &p, nil
}

func (r *Repository) Update(id int64, p *Produto, userID int64) error {
	query := `
		UPDATE sis_produto
		SET nome = COALESCE($1, nome),
		    id_categoria = COALESCE($2, id_categoria),
		    descricao = COALESCE($3, descricao),
		    codigo_barras = COALESCE($4, codigo_barras),
		    modelo = COALESCE($5, modelo),
		    id_usuario_alteracao = $6,
		    data_alteracao = NOW()
		WHERE id_produto = $7
		RETURNING data_alteracao
	`

	return r.db.QueryRow(
		query, p.Nome, p.IDCategoria, p.Descricao, p.CodigoBarras, p.Modelo, userID, id,
	).Scan(&p.DataAlteracao)
}

func (r *Repository) Delete(id int64, userID int64) error {
	query := `
		UPDATE sis_produto
		SET registro_ativo = FALSE,
		    id_usuario_exclusao = $1,
		    data_exclusao = NOW()
		WHERE id_produto = $2
	`

	_, err := r.db.Exec(query, userID, id)
	return err
}

func (r *Repository) ListCategories() ([]Categoria, error) {
	query := `
		SELECT 
			id_categoria, nome, descricao, tipo_categoria,
			data_inclusao, data_alteracao, registro_ativo
		FROM sis_categoria
		WHERE tipo_categoria = 2 AND registro_ativo = TRUE
		ORDER BY nome
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categorias []Categoria
	for rows.Next() {
		var c Categoria
		err := rows.Scan(
			&c.IDCategoria, &c.Nome, &c.Descricao, &c.TipoCategoria,
			&c.DataInclusao, &c.DataAlteracao, &c.RegistroAtivo,
		)
		if err != nil {
			return nil, err
		}
		categorias = append(categorias, c)
	}

	return categorias, nil
}

func (r *Repository) CreateCategory(c *Categoria, userID int64) error {
	query := `
		INSERT INTO sis_categoria (nome, descricao, tipo_categoria, id_usuario_inclusao)
		VALUES ($1, $2, $3, $4)
		RETURNING id_categoria, data_inclusao, data_alteracao
	`

	return r.db.QueryRow(query, c.Nome, c.Descricao, c.TipoCategoria, userID).Scan(
		&c.IDCategoria, &c.DataInclusao, &c.DataAlteracao,
	)
}

func (r *Repository) GetCategoryByID(id int64) (*Categoria, error) {
	query := `
		SELECT 
			id_categoria, nome, descricao, tipo_categoria,
			data_inclusao, data_alteracao, registro_ativo
		FROM sis_categoria
		WHERE id_categoria = $1 AND tipo_categoria = 2 AND registro_ativo = TRUE
	`

	var c Categoria
	err := r.db.QueryRow(query, id).Scan(
		&c.IDCategoria, &c.Nome, &c.Descricao, &c.TipoCategoria,
		&c.DataInclusao, &c.DataAlteracao, &c.RegistroAtivo,
	)

	if err != nil {
		return nil, err
	}

	return &c, nil
}

func (r *Repository) DeleteCategory(id int64, userID int64) error {
	query := `
		UPDATE sis_categoria
		SET registro_ativo = FALSE,
		    id_usuario_exclusao = $1,
		    data_exclusao = NOW()
		WHERE id_categoria = $2
	`

	_, err := r.db.Exec(query, userID, id)
	return err
}
