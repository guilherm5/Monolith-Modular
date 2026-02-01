package empresa

import "time"

type Empresa struct {
	IDEmpresa         int64     `json:"id_empresa"`
	IDPessoa          int64     `json:"id_pessoa"`
	NomeFantasia      string    `json:"nome_fantasia"`
	RazaoSocial       *string   `json:"razao_social,omitempty"`
	CNPJ              *string   `json:"cnpj,omitempty"`
	IDUsuarioInclusao *int64    `json:"id_usuario_inclusao,omitempty"`
	DataInclusao      time.Time `json:"data_inclusao"`
	RegistroAtivo     bool      `json:"registro_ativo"`

	PessoaNome     string  `json:"pessoa_nome,omitempty"`
	PessoaEmail    *string `json:"pessoa_email,omitempty"`
	PessoaTelefone *string `json:"pessoa_telefone,omitempty"`
}

type CreateEmpresaRequest struct {
	NomeFantasia string  `json:"nome_fantasia" binding:"required"`
	RazaoSocial  *string `json:"razao_social"`
	CNPJ         *string `json:"cnpj"`
	Nome         string  `json:"nome" binding:"required"`
	Email        *string `json:"email"`
	Telefone     *string `json:"telefone"`
}

type EmpresasResponse struct {
	Empresas []Empresa `json:"empresas"`
	Total    int       `json:"total"`
}

type UpdateConfiguracaoRequest struct {
	IDEmpresa    int64    `json:"id_empresa" binding:"required"`
	MargemMinima *float64 `json:"margem_minima"`
	MargemMaxima *float64 `json:"margem_maxima"`
	CaixaInicial float64  `json:"caixa_inicial"`
}
