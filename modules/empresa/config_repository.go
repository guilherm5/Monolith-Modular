package empresa

import "database/sql"

type ConfiguracaoEmpresa struct {
	IDConfiguracaoEmpresa int64    `json:"id_configuracao_empresa"`
	IDEmpresa             int64    `json:"id_empresa"`
	MargemMinima          *float64 `json:"margem_minima,omitempty"`
	MargemMaxima          *float64 `json:"margem_maxima,omitempty"`
	CaixaInicial          float64  `json:"caixa_inicial"`
}

func (r *Repository) GetConfiguracao(idEmpresa int64) (*ConfiguracaoEmpresa, error) {
	query := `
		SELECT 
			id_configuracao_empresa, id_empresa, margem_minima, margem_maxima, caixa_inicial
		FROM sis_configuracao_empresa
		WHERE id_empresa = $1 AND registro_ativo = TRUE
		LIMIT 1
	`

	var cfg ConfiguracaoEmpresa
	err := r.db.QueryRow(query, idEmpresa).Scan(
		&cfg.IDConfiguracaoEmpresa,
		&cfg.IDEmpresa,
		&cfg.MargemMinima,
		&cfg.MargemMaxima,
		&cfg.CaixaInicial,
	)

	if err == sql.ErrNoRows {
		return &ConfiguracaoEmpresa{
			IDEmpresa:    idEmpresa,
			CaixaInicial: 0,
		}, nil
	}

	if err != nil {
		return nil, err
	}

	return &cfg, nil
}

func (r *Repository) SaveConfiguracao(cfg *ConfiguracaoEmpresa, userID int64) error {
	var existingID int64
	checkQuery := `SELECT id_configuracao_empresa FROM sis_configuracao_empresa WHERE id_empresa = $1 AND registro_ativo = TRUE`
	err := r.db.QueryRow(checkQuery, cfg.IDEmpresa).Scan(&existingID)

	if err == sql.ErrNoRows {
		insertQuery := `
			INSERT INTO sis_configuracao_empresa (
				id_empresa, margem_minima, margem_maxima, caixa_inicial, id_usuario_inclusao
			) VALUES ($1, $2, $3, $4, $5)
			RETURNING id_configuracao_empresa
		`
		return r.db.QueryRow(
			insertQuery, cfg.IDEmpresa, cfg.MargemMinima, cfg.MargemMaxima, cfg.CaixaInicial, userID,
		).Scan(&cfg.IDConfiguracaoEmpresa)
	}

	if err != nil {
		return err
	}

	updateQuery := `
		UPDATE sis_configuracao_empresa
		SET margem_minima = $1,
		    margem_maxima = $2,
		    caixa_inicial = $3,
		    id_usuario_alteracao = $4,
		    data_alteracao = NOW()
		WHERE id_empresa = $5
		RETURNING id_configuracao_empresa
	`

	return r.db.QueryRow(
		updateQuery, cfg.MargemMinima, cfg.MargemMaxima, cfg.CaixaInicial, userID, cfg.IDEmpresa,
	).Scan(&cfg.IDConfiguracaoEmpresa)
}
