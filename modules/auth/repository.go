package auth

import (
	"database/sql"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) FindByEmail(email string) (*Usuario, error) {
	query := `
		SELECT 
			id_usuario, id_pessoa, nome_usuario, email, senha,
			id_usuario_inclusao, id_usuario_alteracao, id_usuario_exclusao,
			data_inclusao, data_alteracao, data_exclusao, registro_ativo
		FROM sis_usuario
		WHERE email = $1 AND registro_ativo = TRUE
	`

	usuario := &Usuario{}
	err := r.db.QueryRow(query, email).Scan(
		&usuario.IDUsuario,
		&usuario.IDPessoa,
		&usuario.NomeUsuario,
		&usuario.Email,
		&usuario.Senha,
		&usuario.IDUsuarioInclusao,
		&usuario.IDUsuarioAlteracao,
		&usuario.IDUsuarioExclusao,
		&usuario.DataInclusao,
		&usuario.DataAlteracao,
		&usuario.DataExclusao,
		&usuario.RegistroAtivo,
	)

	if err != nil {
		return nil, err
	}

	return usuario, nil
}

func (r *Repository) FindByID(id int64) (*Usuario, error) {
	query := `
		SELECT 
			id_usuario, id_pessoa, nome_usuario, email, senha,
			id_usuario_inclusao, id_usuario_alteracao, id_usuario_exclusao,
			data_inclusao, data_alteracao, data_exclusao, registro_ativo
		FROM sis_usuario
		WHERE id_usuario = $1 AND registro_ativo = TRUE
	`

	usuario := &Usuario{}
	err := r.db.QueryRow(query, id).Scan(
		&usuario.IDUsuario,
		&usuario.IDPessoa,
		&usuario.NomeUsuario,
		&usuario.Email,
		&usuario.Senha,
		&usuario.IDUsuarioInclusao,
		&usuario.IDUsuarioAlteracao,
		&usuario.IDUsuarioExclusao,
		&usuario.DataInclusao,
		&usuario.DataAlteracao,
		&usuario.DataExclusao,
		&usuario.RegistroAtivo,
	)

	if err != nil {
		return nil, err
	}

	return usuario, nil
}

func (r *Repository) GetUserModules(userID int64) ([]Modulo, error) {
	query := `
		SELECT 
			m.id_modulo,
			m.nome,
			m.codigo,
			m.descricao,
			m.icone,
			m.rota,
			m.ordem
		FROM sis_modulo m
		INNER JOIN sis_usuario_modulo um ON um.id_modulo = m.id_modulo
		WHERE um.id_usuario = $1
		  AND um.registro_ativo = TRUE
		  AND m.ativo = TRUE
		ORDER BY m.ordem
	`

	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var modulos []Modulo
	for rows.Next() {
		var modulo Modulo
		err := rows.Scan(
			&modulo.IDModulo,
			&modulo.Nome,
			&modulo.Codigo,
			&modulo.Descricao,
			&modulo.Icone,
			&modulo.Rota,
			&modulo.Ordem,
		)
		if err != nil {
			return nil, err
		}
		modulos = append(modulos, modulo)
	}

	return modulos, nil
}

func (r *Repository) GetUserEmpresas(userID int64) ([]Empresa, error) {
	query := `
		SELECT 
			e.id_empresa,
			e.nome_fantasia,
			e.razao_social,
			e.cnpj
		FROM sis_empresa e
		INNER JOIN sis_usuario_empresa ue ON ue.id_empresa = e.id_empresa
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
		var emp Empresa
		err := rows.Scan(&emp.IDEmpresa, &emp.NomeFantasia, &emp.RazaoSocial, &emp.CNPJ)
		if err != nil {
			return nil, err
		}
		empresas = append(empresas, emp)
	}

	return empresas, nil
}
