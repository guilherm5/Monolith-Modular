package auth

import "time"

type Usuario struct {
	IDUsuario          int64      `json:"id_usuario"`
	IDPessoa           int64      `json:"id_pessoa"`
	NomeUsuario        string     `json:"nome_usuario"`
	Email              string     `json:"email"`
	Senha              string     `json:"-"`
	IDUsuarioInclusao  *int64     `json:"id_usuario_inclusao,omitempty"`
	IDUsuarioAlteracao *int64     `json:"id_usuario_alteracao,omitempty"`
	IDUsuarioExclusao  *int64     `json:"id_usuario_exclusao,omitempty"`
	DataInclusao       time.Time  `json:"data_inclusao"`
	DataAlteracao      time.Time  `json:"data_alteracao"`
	DataExclusao       *time.Time `json:"data_exclusao,omitempty"`
	RegistroAtivo      bool       `json:"registro_ativo"`
}

type LoginRequest struct {
	Email string `json:"email" binding:"required,email"`
	Senha string `json:"senha" binding:"required,min=6"`
}

type LoginData struct {
	Token string `json:"token"`
}

type LoginResponse struct {
	Login *LoginData `json:"login"`
}

type Modulo struct {
	IDModulo  int64  `json:"id_modulo"`
	Nome      string `json:"nome"`
	Codigo    string `json:"codigo"`
	Descricao string `json:"descricao"`
	Icone     string `json:"icone"`
	Rota      string `json:"rota"`
	Ordem     int    `json:"ordem"`
}

type ModulosResponse struct {
	Modulos []Modulo `json:"modulos"`
}

type Empresa struct {
	IDEmpresa    int64   `json:"id_empresa"`
	NomeFantasia string  `json:"nome_fantasia"`
	RazaoSocial  *string `json:"razao_social,omitempty"`
	CNPJ         *string `json:"cnpj,omitempty"`
}

type EmpresasResponse struct {
	Empresas []Empresa `json:"empresas"`
}
