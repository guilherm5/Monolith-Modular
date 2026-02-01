package empresa

import "database/sql"

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) List(userID int64) ([]Empresa, error) {
	query := `
		SELECT 
			e.id_empresa, e.id_pessoa, e.nome_fantasia, e.razao_social, e.cnpj,
			e.data_inclusao, e.registro_ativo,
			p.nome as pessoa_nome,
			p.email as pessoa_email,
			p.telefone as pessoa_telefone
		FROM sis_empresa e
		JOIN sis_pessoa p ON p.id_pessoa = e.id_pessoa
		JOIN sis_usuario_empresa ue ON ue.id_empresa = e.id_empresa
		WHERE ue.id_usuario = $1
		  AND ue.registro_ativo = TRUE
		  AND e.registro_ativo = TRUE
		ORDER BY e.nome_fantasia
	`

	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var empresas []Empresa
	for rows.Next() {
		var e Empresa
		err := rows.Scan(
			&e.IDEmpresa, &e.IDPessoa, &e.NomeFantasia, &e.RazaoSocial, &e.CNPJ,
			&e.DataInclusao, &e.RegistroAtivo,
			&e.PessoaNome, &e.PessoaEmail, &e.PessoaTelefone,
		)
		if err != nil {
			return nil, err
		}
		empresas = append(empresas, e)
	}

	return empresas, nil
}

func (r *Repository) Create(e *Empresa, userID int64) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var idPessoa int64
	queryPessoa := `
		INSERT INTO sis_pessoa (nome, tipo_pessoa, cpf_cnpj, email, telefone, id_usuario_inclusao)
		VALUES ($1, 2, $2, $3, $4, $5)
		RETURNING id_pessoa
	`
	err = tx.QueryRow(queryPessoa, e.PessoaNome, e.CNPJ, e.PessoaEmail, e.PessoaTelefone, userID).Scan(&idPessoa)
	if err != nil {
		return err
	}

	queryEmpresa := `
		INSERT INTO sis_empresa (id_pessoa, nome_fantasia, razao_social, cnpj, id_usuario_inclusao)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id_empresa, data_inclusao
	`
	err = tx.QueryRow(queryEmpresa, idPessoa, e.NomeFantasia, e.RazaoSocial, e.CNPJ, userID).Scan(&e.IDEmpresa, &e.DataInclusao)
	if err != nil {
		return err
	}

	queryVinculo := `
		INSERT INTO sis_usuario_empresa (id_usuario, id_empresa, id_usuario_inclusao)
		VALUES ($1, $2, $3)
	`
	_, err = tx.Exec(queryVinculo, userID, e.IDEmpresa, userID)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (r *Repository) Delete(id int64, userID int64) error {
	query := `
		UPDATE sis_empresa
		SET registro_ativo = FALSE,
		    id_usuario_exclusao = $1,
		    data_exclusao = NOW()
		WHERE id_empresa = $2
	`

	_, err := r.db.Exec(query, userID, id)
	return err
}
