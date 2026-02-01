-- ============================================
-- MIGRATION 0001: Criação Completa do Banco de Dados
-- Sistema: Próximo Passo - Gestão de Revenda
-- Descrição: Cria todas as tabelas, views, módulos e permissões
-- Data: 2025-11-04
-- ============================================

-- ============================================
-- DROP: VIEWs (executar antes das tabelas)
-- ============================================
DROP VIEW IF EXISTS vw_produtos_mais_vendidos CASCADE;
DROP VIEW IF EXISTS vw_dashboard_mensal CASCADE;
DROP VIEW IF EXISTS vw_estoque_empresa CASCADE;
DROP VIEW IF EXISTS vw_fluxo_caixa_completo CASCADE;
DROP VIEW IF EXISTS vw_usuario_modulos CASCADE;

-- ============================================
-- DROP: Tabelas (ordem reversa das dependências)
-- ============================================
DROP TABLE IF EXISTS sis_usuario_modulo CASCADE;
DROP TABLE IF EXISTS sis_modulo CASCADE;
DROP TABLE IF EXISTS sis_despesa_receita CASCADE;
DROP TABLE IF EXISTS sis_venda CASCADE;
DROP TABLE IF EXISTS sis_compra CASCADE;
DROP TABLE IF EXISTS sis_configuracao_empresa CASCADE;
DROP TABLE IF EXISTS sis_produto CASCADE;
DROP TABLE IF EXISTS sis_categoria CASCADE;
DROP TABLE IF EXISTS sis_usuario_empresa CASCADE;
DROP TABLE IF EXISTS sis_empresa CASCADE;
DROP TABLE IF EXISTS sis_usuario CASCADE;
DROP TABLE IF EXISTS sis_pessoa CASCADE;

-- ============================================
-- TABELA: Pessoa (entidades base do sistema)
-- ============================================
CREATE TABLE public.sis_pessoa (
	id_pessoa				BIGSERIAL
	, nome					TEXT NOT NULL
	, tipo_pessoa			BIGINT NOT NULL       -- '1 - FISICA' ou '2 - JURIDICA'
	, cpf_cnpj				TEXT
	, email					TEXT
	, telefone				TEXT
	, id_usuario_inclusao	BIGINT
	, id_usuario_alteracao	BIGINT
	, id_usuario_exclusao	BIGINT
	, data_inclusao			TIMESTAMP DEFAULT NOW()
	, data_alteracao		TIMESTAMP DEFAULT NOW()
	, data_exclusao			TIMESTAMP
	, registro_ativo		BOOLEAN DEFAULT TRUE
	, CONSTRAINT pk_sis_pessoa PRIMARY KEY (id_pessoa)
);

-- ============================================
-- TABELA: Usuário do sistema
-- ============================================
CREATE TABLE public.sis_usuario (
	id_usuario				BIGSERIAL
	, id_pessoa				BIGINT NOT NULL
	, nome_usuario			TEXT NOT NULL
	, email					TEXT NOT NULL
	, senha					TEXT NOT NULL
	, id_usuario_inclusao	BIGINT
	, id_usuario_alteracao	BIGINT
	, id_usuario_exclusao	BIGINT
	, data_inclusao			TIMESTAMP DEFAULT NOW()
	, data_alteracao		TIMESTAMP DEFAULT NOW()
	, data_exclusao			TIMESTAMP
	, registro_ativo		BOOLEAN DEFAULT TRUE
	, CONSTRAINT pk_sis_usuario PRIMARY KEY (id_usuario)
);

-- ============================================
-- TABELA: Empresa
-- ============================================
CREATE TABLE public.sis_empresa (
	id_empresa					BIGSERIAL
	, id_pessoa					BIGINT NOT NULL
	, nome_fantasia				TEXT NOT NULL
	, razao_social				TEXT
	, cnpj						TEXT
	, id_usuario_inclusao		BIGINT
	, id_usuario_alteracao		BIGINT
	, id_usuario_exclusao		BIGINT
	, data_inclusao				TIMESTAMP DEFAULT NOW()
	, data_alteracao			TIMESTAMP DEFAULT NOW()
	, data_exclusao				TIMESTAMP
	, registro_ativo			BOOLEAN DEFAULT TRUE
	, CONSTRAINT pk_sis_empresa PRIMARY KEY (id_empresa)
);

-- ============================================
-- TABELA: Associação entre Usuário e Empresa
-- (controle de acesso multiempresa)
-- ============================================
CREATE TABLE public.sis_usuario_empresa (
	id_usuario_empresa			BIGSERIAL
	, id_usuario				BIGINT NOT NULL
	, id_empresa				BIGINT NOT NULL
	, id_usuario_inclusao		BIGINT
	, id_usuario_alteracao		BIGINT
	, id_usuario_exclusao		BIGINT
	, data_inclusao				TIMESTAMP DEFAULT NOW()
	, data_alteracao			TIMESTAMP DEFAULT NOW()
	, data_exclusao				TIMESTAMP
	, registro_ativo			BOOLEAN DEFAULT TRUE
  , CONSTRAINT pk_sis_usuario_empresa PRIMARY KEY (id_usuario_empresa)
);

-- ============================================
-- TABELA: Categoria (global - múltiplos tipos)
-- ============================================
CREATE TABLE public.sis_categoria (
	id_categoria			BIGSERIAL
	, nome					TEXT NOT NULL
	, descricao				TEXT
	, tipo_categoria		BIGINT NOT NULL  -- '1 - PESSOA', '2 - PRODUTO', '3 - FINANCEIRO', etc
	, id_usuario_inclusao	BIGINT
	, id_usuario_alteracao	BIGINT
	, id_usuario_exclusao	BIGINT
	, data_inclusao			TIMESTAMP DEFAULT NOW()
	, data_alteracao		TIMESTAMP DEFAULT NOW()
	, data_exclusao			TIMESTAMP
	, registro_ativo		BOOLEAN DEFAULT TRUE
	, CONSTRAINT pk_sis_categoria PRIMARY KEY (id_categoria)
);

-- ============================================
-- TABELA: Produto (cadastro global)
-- ============================================
CREATE TABLE public.sis_produto (
	id_produto				BIGSERIAL
    , nome					TEXT NOT NULL
    , id_categoria			BIGINT NOT NULL -- FK - sis_categoria (tipo_categoria = 2 - PRODUTO)
    , descricao				TEXT
    , codigo_barras			TEXT
    , modelo				TEXT            -- Modelo/SKU do produto (ex: "iPhone 11 Pro 64GB")
	, id_usuario_inclusao	BIGINT
	, id_usuario_alteracao	BIGINT
	, id_usuario_exclusao	BIGINT
    , data_inclusao			TIMESTAMP DEFAULT NOW()
    , data_alteracao		TIMESTAMP DEFAULT NOW()
    , data_exclusao			TIMESTAMP
    , registro_ativo		BOOLEAN DEFAULT TRUE
    , CONSTRAINT pk_sis_produto PRIMARY KEY (id_produto)
);

-- ============================================
-- TABELA: Compra de Produtos
-- ============================================
CREATE TABLE public.sis_compra (
	id_compra					BIGSERIAL
	, id_empresa				BIGINT NOT NULL -- FK - sis_empresa
	, id_produto				BIGINT NOT NULL -- FK - sis_produto
	, quantidade				INTEGER NOT NULL
	, preco_unitario			NUMERIC(12,2) NOT NULL
	, valor_total				NUMERIC(12,2) NOT NULL
	, data_compra				DATE DEFAULT CURRENT_DATE
	, observacao				TEXT
	, id_usuario_inclusao		BIGINT
	, id_usuario_alteracao		BIGINT
	, id_usuario_exclusao		BIGINT
	, data_inclusao				TIMESTAMP DEFAULT NOW()
	, data_alteracao			TIMESTAMP DEFAULT NOW()
	, data_exclusao				TIMESTAMP
	, registro_ativo			BOOLEAN DEFAULT TRUE
	, CONSTRAINT pk_sis_compra PRIMARY KEY (id_compra)
);

-- ============================================
-- TABELA: Venda de Produtos
-- ============================================
CREATE TABLE public.sis_venda (
	id_venda					BIGSERIAL
	, id_empresa				BIGINT NOT NULL -- FK - sis_empresa
	, id_produto				BIGINT NOT NULL -- FK - sis_produto
	, id_compra					BIGINT          -- FK - sis_compra (vincula venda à compra específica para cálculo de margem)
	, quantidade				INTEGER NOT NULL
	, preco_unitario			NUMERIC(12,2) NOT NULL  -- Preço de venda unitário
	, valor_total				NUMERIC(12,2) NOT NULL  -- Total da venda
	, custo_unitario			NUMERIC(12,2)           -- Backup: custo quando id_compra é NULL (múltiplas compras/manual)
	, margem_lucro				NUMERIC(7,2)            -- % de margem calculada
	, data_venda				DATE DEFAULT CURRENT_DATE
	, observacao				TEXT
	, id_usuario_inclusao		BIGINT
	, id_usuario_alteracao		BIGINT
	, id_usuario_exclusao		BIGINT
	, data_inclusao				TIMESTAMP DEFAULT NOW()
	, data_alteracao			TIMESTAMP DEFAULT NOW()
	, data_exclusao				TIMESTAMP
	, registro_ativo			BOOLEAN DEFAULT TRUE
	, CONSTRAINT pk_sis_venda PRIMARY KEY (id_venda)
);

-- ============================================
-- TABELA: Despesas e Receitas (movimentações avulsas)
-- ============================================
CREATE TABLE public.sis_despesa_receita (
	id_despesa_receita			BIGSERIAL
    , id_empresa				BIGINT NOT NULL -- FK - sis_empresa
    , tipo_movimentacao			BIGINT NOT NULL -- '1 - ENTRADA/RECEITA' ou '2 - SAIDA/DESPESA'
    , id_categoria				BIGINT NOT NULL -- FK - sis_categoria (tipo_categoria = 3 - FINANCEIRO)
    , valor						NUMERIC(12,2) NOT NULL
    , descricao					TEXT NOT NULL
    , data_movimentacao			DATE DEFAULT CURRENT_DATE
    , forma_pagamento			BIGINT          -- '1 - DINHEIRO', '2 - PIX', '3 - CARTAO_DEBITO', '4 - CARTAO_CREDITO', '5 - BOLETO', '6 - TRANSFERENCIA'
    , parcelas					INTEGER DEFAULT 1
    , status_pagamento			BIGINT DEFAULT 1  -- '1 - PAGO', '2 - PENDENTE', '3 - ATRASADO', '4 - CANCELADO'
	, id_usuario_inclusao		BIGINT
	, id_usuario_alteracao		BIGINT
	, id_usuario_exclusao		BIGINT
    , data_inclusao				TIMESTAMP DEFAULT NOW()
    , data_alteracao			TIMESTAMP DEFAULT NOW()
    , data_exclusao				TIMESTAMP
    , registro_ativo			BOOLEAN DEFAULT TRUE
    , CONSTRAINT pk_sis_despesa_receita PRIMARY KEY (id_despesa_receita)
);

-- ============================================
-- TABELA: Configurações da empresa
-- ============================================
CREATE TABLE public.sis_configuracao_empresa (
	id_configuracao_empresa	BIGSERIAL
  , id_empresa				BIGINT NOT NULL -- FK - sis_empresa
  , margem_minima			NUMERIC(7,2)
  , margem_maxima			NUMERIC(7,2)
  , caixa_inicial			NUMERIC(12,2) DEFAULT 0  -- Saldo inicial em caixa
  , id_usuario_inclusao		BIGINT
  , id_usuario_alteracao	BIGINT
  , id_usuario_exclusao		BIGINT
  , data_inclusao			TIMESTAMP DEFAULT NOW()
  , data_alteracao			TIMESTAMP DEFAULT NOW()
  , data_exclusao			TIMESTAMP
  , registro_ativo			BOOLEAN DEFAULT TRUE
  , CONSTRAINT pk_sis_configuracao_empresa PRIMARY KEY (id_configuracao_empresa)
);

-- ============================================
-- TABELA: Módulos do Sistema
-- ============================================
CREATE TABLE public.sis_modulo (
	id_modulo				BIGSERIAL
	, nome					TEXT NOT NULL           -- Ex: "Gerenciamento de Produtos", "Vendas", "Compras"
	, codigo				TEXT NOT NULL UNIQUE    -- Ex: "PRODUTOS", "VENDAS", "COMPRAS" (usar no código)
	, descricao				TEXT
	, icone					TEXT                    -- Nome do ícone (para usar no frontend)
	, rota					TEXT                    -- Rota no frontend (ex: "/produtos")
	, ordem					INTEGER DEFAULT 0       -- Ordem de exibição no menu
	, ativo					BOOLEAN DEFAULT TRUE    -- Módulo está ativo no sistema
	, id_usuario_inclusao	BIGINT
	, id_usuario_alteracao	BIGINT
	, id_usuario_exclusao	BIGINT
	, data_inclusao			TIMESTAMP DEFAULT NOW()
	, data_alteracao		TIMESTAMP DEFAULT NOW()
	, data_exclusao			TIMESTAMP
	, registro_ativo		BOOLEAN DEFAULT TRUE
	, CONSTRAINT pk_sis_modulo PRIMARY KEY (id_modulo)
);

-- ============================================
-- TABELA: Associação Usuário x Módulo
-- (controle de acesso por módulo)
-- ============================================
CREATE TABLE public.sis_usuario_modulo (
	id_usuario_modulo		BIGSERIAL
	, id_usuario			BIGINT NOT NULL         -- FK - sis_usuario
	, id_modulo				BIGINT NOT NULL         -- FK - sis_modulo
	, id_usuario_inclusao	BIGINT
	, id_usuario_alteracao	BIGINT
	, id_usuario_exclusao	BIGINT
	, data_inclusao			TIMESTAMP DEFAULT NOW()
	, data_alteracao		TIMESTAMP DEFAULT NOW()
	, data_exclusao			TIMESTAMP
	, registro_ativo		BOOLEAN DEFAULT TRUE
	, CONSTRAINT pk_sis_usuario_modulo PRIMARY KEY (id_usuario_modulo)
	, CONSTRAINT uk_usuario_modulo UNIQUE (id_usuario, id_modulo) -- Não permite duplicação
);

-- ============================================
-- FOREIGN KEYS
-- ============================================
ALTER TABLE public.sis_usuario
  ADD CONSTRAINT fk_sis_usuario_pessoa FOREIGN KEY (id_pessoa)
  REFERENCES public.sis_pessoa (id_pessoa);

ALTER TABLE public.sis_empresa
  ADD CONSTRAINT fk_sis_empresa_pessoa FOREIGN KEY (id_pessoa)
  REFERENCES public.sis_pessoa (id_pessoa);

ALTER TABLE public.sis_usuario_empresa
  ADD CONSTRAINT fk_sis_usuario_empresa_usuario FOREIGN KEY (id_usuario)
  REFERENCES public.sis_usuario (id_usuario);

ALTER TABLE public.sis_usuario_empresa
  ADD CONSTRAINT fk_sis_usuario_empresa_empresa FOREIGN KEY (id_empresa)
  REFERENCES public.sis_empresa (id_empresa);

ALTER TABLE public.sis_despesa_receita
  ADD CONSTRAINT fk_sis_despesa_receita_empresa FOREIGN KEY (id_empresa)
  REFERENCES public.sis_empresa (id_empresa);

ALTER TABLE public.sis_configuracao_empresa
  ADD CONSTRAINT fk_sis_configuracao_empresa_empresa FOREIGN KEY (id_empresa)
  REFERENCES public.sis_empresa (id_empresa);

ALTER TABLE public.sis_produto
	ADD CONSTRAINT fk_sis_produto_categoria FOREIGN KEY (id_categoria)
	REFERENCES public.sis_categoria (id_categoria);

ALTER TABLE public.sis_compra
	ADD CONSTRAINT fk_sis_compra_empresa FOREIGN KEY (id_empresa)
	REFERENCES public.sis_empresa (id_empresa);

ALTER TABLE public.sis_compra
	ADD CONSTRAINT fk_sis_compra_produto FOREIGN KEY (id_produto)
	REFERENCES public.sis_produto (id_produto);

ALTER TABLE public.sis_venda
	ADD CONSTRAINT fk_sis_venda_empresa FOREIGN KEY (id_empresa)
	REFERENCES public.sis_empresa (id_empresa);

ALTER TABLE public.sis_venda
	ADD CONSTRAINT fk_sis_venda_produto FOREIGN KEY (id_produto)
	REFERENCES public.sis_produto (id_produto);

ALTER TABLE public.sis_venda
	ADD CONSTRAINT fk_sis_venda_compra FOREIGN KEY (id_compra)
	REFERENCES public.sis_compra (id_compra);

ALTER TABLE public.sis_despesa_receita
	ADD CONSTRAINT fk_sis_despesa_receita_categoria FOREIGN KEY (id_categoria)
	REFERENCES public.sis_categoria (id_categoria);

ALTER TABLE public.sis_usuario_modulo
	ADD CONSTRAINT fk_sis_usuario_modulo_usuario FOREIGN KEY (id_usuario)
	REFERENCES public.sis_usuario (id_usuario);

ALTER TABLE public.sis_usuario_modulo
	ADD CONSTRAINT fk_sis_usuario_modulo_modulo FOREIGN KEY (id_modulo)
	REFERENCES public.sis_modulo (id_modulo);

-- ============================================
-- FOREIGN KEYS: Auditoria (usuário inclusão/alteração)
-- ============================================

-- sis_pessoa
ALTER TABLE public.sis_pessoa
	ADD CONSTRAINT fk_sis_pessoa_usuario_inclusao FOREIGN KEY (id_usuario_inclusao)
	REFERENCES public.sis_usuario (id_usuario);

ALTER TABLE public.sis_pessoa
	ADD CONSTRAINT fk_sis_pessoa_usuario_alteracao FOREIGN KEY (id_usuario_alteracao)
	REFERENCES public.sis_usuario (id_usuario);

-- sis_usuario
ALTER TABLE public.sis_usuario
	ADD CONSTRAINT fk_sis_usuario_usuario_inclusao FOREIGN KEY (id_usuario_inclusao)
	REFERENCES public.sis_usuario (id_usuario);

ALTER TABLE public.sis_usuario
	ADD CONSTRAINT fk_sis_usuario_usuario_alteracao FOREIGN KEY (id_usuario_alteracao)
	REFERENCES public.sis_usuario (id_usuario);

-- sis_empresa
ALTER TABLE public.sis_empresa
	ADD CONSTRAINT fk_sis_empresa_usuario_inclusao FOREIGN KEY (id_usuario_inclusao)
	REFERENCES public.sis_usuario (id_usuario);

ALTER TABLE public.sis_empresa
	ADD CONSTRAINT fk_sis_empresa_usuario_alteracao FOREIGN KEY (id_usuario_alteracao)
	REFERENCES public.sis_usuario (id_usuario);

-- sis_usuario_empresa
ALTER TABLE public.sis_usuario_empresa
	ADD CONSTRAINT fk_sis_usuario_empresa_usuario_inclusao FOREIGN KEY (id_usuario_inclusao)
	REFERENCES public.sis_usuario (id_usuario);

ALTER TABLE public.sis_usuario_empresa
	ADD CONSTRAINT fk_sis_usuario_empresa_usuario_alteracao FOREIGN KEY (id_usuario_alteracao)
	REFERENCES public.sis_usuario (id_usuario);

-- sis_categoria
ALTER TABLE public.sis_categoria
	ADD CONSTRAINT fk_sis_categoria_usuario_inclusao FOREIGN KEY (id_usuario_inclusao)
	REFERENCES public.sis_usuario (id_usuario);

ALTER TABLE public.sis_categoria
	ADD CONSTRAINT fk_sis_categoria_usuario_alteracao FOREIGN KEY (id_usuario_alteracao)
	REFERENCES public.sis_usuario (id_usuario);

-- sis_produto
ALTER TABLE public.sis_produto
	ADD CONSTRAINT fk_sis_produto_usuario_inclusao FOREIGN KEY (id_usuario_inclusao)
	REFERENCES public.sis_usuario (id_usuario);

ALTER TABLE public.sis_produto
	ADD CONSTRAINT fk_sis_produto_usuario_alteracao FOREIGN KEY (id_usuario_alteracao)
	REFERENCES public.sis_usuario (id_usuario);

-- sis_despesa_receita
ALTER TABLE public.sis_despesa_receita
	ADD CONSTRAINT fk_sis_despesa_receita_usuario_inclusao FOREIGN KEY (id_usuario_inclusao)
	REFERENCES public.sis_usuario (id_usuario);

ALTER TABLE public.sis_despesa_receita
	ADD CONSTRAINT fk_sis_despesa_receita_usuario_alteracao FOREIGN KEY (id_usuario_alteracao)
	REFERENCES public.sis_usuario (id_usuario);

-- sis_configuracao_empresa
ALTER TABLE public.sis_configuracao_empresa
	ADD CONSTRAINT fk_sis_configuracao_empresa_usuario_inclusao FOREIGN KEY (id_usuario_inclusao)
	REFERENCES public.sis_usuario (id_usuario);

ALTER TABLE public.sis_configuracao_empresa
	ADD CONSTRAINT fk_sis_configuracao_empresa_usuario_alteracao FOREIGN KEY (id_usuario_alteracao)
	REFERENCES public.sis_usuario (id_usuario);

-- sis_compra
ALTER TABLE public.sis_compra
	ADD CONSTRAINT fk_sis_compra_usuario_inclusao FOREIGN KEY (id_usuario_inclusao)
	REFERENCES public.sis_usuario (id_usuario);

ALTER TABLE public.sis_compra
	ADD CONSTRAINT fk_sis_compra_usuario_alteracao FOREIGN KEY (id_usuario_alteracao)
	REFERENCES public.sis_usuario (id_usuario);

ALTER TABLE public.sis_compra
	ADD CONSTRAINT fk_sis_compra_usuario_exclusao FOREIGN KEY (id_usuario_exclusao)
	REFERENCES public.sis_usuario (id_usuario);

-- sis_venda
ALTER TABLE public.sis_venda
	ADD CONSTRAINT fk_sis_venda_usuario_inclusao FOREIGN KEY (id_usuario_inclusao)
	REFERENCES public.sis_usuario (id_usuario);

ALTER TABLE public.sis_venda
	ADD CONSTRAINT fk_sis_venda_usuario_alteracao FOREIGN KEY (id_usuario_alteracao)
	REFERENCES public.sis_usuario (id_usuario);

ALTER TABLE public.sis_venda
	ADD CONSTRAINT fk_sis_venda_usuario_exclusao FOREIGN KEY (id_usuario_exclusao)
	REFERENCES public.sis_usuario (id_usuario);

-- sis_modulo
ALTER TABLE public.sis_modulo
	ADD CONSTRAINT fk_sis_modulo_usuario_inclusao FOREIGN KEY (id_usuario_inclusao)
	REFERENCES public.sis_usuario (id_usuario);

ALTER TABLE public.sis_modulo
	ADD CONSTRAINT fk_sis_modulo_usuario_alteracao FOREIGN KEY (id_usuario_alteracao)
	REFERENCES public.sis_usuario (id_usuario);

-- sis_usuario_modulo
ALTER TABLE public.sis_usuario_modulo
	ADD CONSTRAINT fk_sis_usuario_modulo_usuario_inclusao FOREIGN KEY (id_usuario_inclusao)
	REFERENCES public.sis_usuario (id_usuario);

ALTER TABLE public.sis_usuario_modulo
	ADD CONSTRAINT fk_sis_usuario_modulo_usuario_alteracao FOREIGN KEY (id_usuario_alteracao)
	REFERENCES public.sis_usuario (id_usuario);

-- ============================================
-- FOREIGN KEYS: Auditoria (usuário exclusão)
-- ============================================

-- sis_pessoa
ALTER TABLE public.sis_pessoa
	ADD CONSTRAINT fk_sis_pessoa_usuario_exclusao FOREIGN KEY (id_usuario_exclusao)
	REFERENCES public.sis_usuario (id_usuario);

-- sis_usuario
ALTER TABLE public.sis_usuario
	ADD CONSTRAINT fk_sis_usuario_usuario_exclusao FOREIGN KEY (id_usuario_exclusao)
	REFERENCES public.sis_usuario (id_usuario);

-- sis_empresa
ALTER TABLE public.sis_empresa
	ADD CONSTRAINT fk_sis_empresa_usuario_exclusao FOREIGN KEY (id_usuario_exclusao)
	REFERENCES public.sis_usuario (id_usuario);

-- sis_usuario_empresa
ALTER TABLE public.sis_usuario_empresa
	ADD CONSTRAINT fk_sis_usuario_empresa_usuario_exclusao FOREIGN KEY (id_usuario_exclusao)
	REFERENCES public.sis_usuario (id_usuario);

-- sis_categoria
ALTER TABLE public.sis_categoria
	ADD CONSTRAINT fk_sis_categoria_usuario_exclusao FOREIGN KEY (id_usuario_exclusao)
	REFERENCES public.sis_usuario (id_usuario);

-- sis_produto
ALTER TABLE public.sis_produto
	ADD CONSTRAINT fk_sis_produto_usuario_exclusao FOREIGN KEY (id_usuario_exclusao)
	REFERENCES public.sis_usuario (id_usuario);

-- sis_despesa_receita
ALTER TABLE public.sis_despesa_receita
	ADD CONSTRAINT fk_sis_despesa_receita_usuario_exclusao FOREIGN KEY (id_usuario_exclusao)
	REFERENCES public.sis_usuario (id_usuario);

-- sis_configuracao_empresa
ALTER TABLE public.sis_configuracao_empresa
	ADD CONSTRAINT fk_sis_configuracao_empresa_usuario_exclusao FOREIGN KEY (id_usuario_exclusao)
	REFERENCES public.sis_usuario (id_usuario);

-- sis_modulo
ALTER TABLE public.sis_modulo
	ADD CONSTRAINT fk_sis_modulo_usuario_exclusao FOREIGN KEY (id_usuario_exclusao)
	REFERENCES public.sis_usuario (id_usuario);

-- sis_usuario_modulo
ALTER TABLE public.sis_usuario_modulo
	ADD CONSTRAINT fk_sis_usuario_modulo_usuario_exclusao FOREIGN KEY (id_usuario_exclusao)
	REFERENCES public.sis_usuario (id_usuario);

-- ============================================
-- DADOS INICIAIS: Módulos do Sistema
-- ============================================
INSERT INTO sis_modulo (nome, codigo, descricao, icone, rota, ordem, ativo) VALUES
('Dashboard', 'DASHBOARD', 'Painel principal com visão geral do negócio', 'dashboard', '/', 1, TRUE),
('Gerenciamento de Produtos', 'PRODUTOS', 'Cadastro e controle de produtos', 'package', '/produtos', 2, TRUE),
('Vendas', 'VENDAS', 'Registro e acompanhamento de vendas', 'trending-up', '/vendas', 3, TRUE),
('Compras', 'COMPRAS', 'Registro e controle de compras', 'shopping-cart', '/compras', 4, TRUE),
('Financeiro', 'FINANCEIRO', 'Despesas, receitas e fluxo de caixa', 'dollar-sign', '/financeiro', 5, TRUE),
('Relatórios', 'RELATORIOS', 'Relatórios e análises gerenciais', 'bar-chart', '/relatorios', 6, TRUE),
('Empresas', 'EMPRESAS', 'Gerenciamento de empresas', 'building', '/empresas', 7, TRUE),
('Configurações', 'CONFIGURACOES', 'Configurações do sistema', 'settings', '/configuracoes', 8, TRUE);

-- ============================================
-- VIEWS: Relatórios e Consultas
-- ============================================

-- VIEW: Fluxo de Caixa Completo (unifica compras, vendas e despesas/receitas)
CREATE OR REPLACE VIEW vw_fluxo_caixa_completo AS
SELECT 
    c.id_empresa,
    c.data_compra as data_movimentacao,
    'COMPRA' as tipo_operacao,
    'SAIDA' as tipo_movimentacao,
    p.nome as descricao,
    c.valor_total as valor,
    NULL as forma_pagamento,
    NULL as status_pagamento,
    c.registro_ativo
FROM sis_compra c
JOIN sis_produto p ON p.id_produto = c.id_produto
WHERE c.registro_ativo = TRUE

UNION ALL

SELECT 
    v.id_empresa,
    v.data_venda as data_movimentacao,
    'VENDA' as tipo_operacao,
    'ENTRADA' as tipo_movimentacao,
    p.nome as descricao,
    v.valor_total as valor,
    NULL as forma_pagamento,
    NULL as status_pagamento,
    v.registro_ativo
FROM sis_venda v
JOIN sis_produto p ON p.id_produto = v.id_produto
WHERE v.registro_ativo = TRUE

UNION ALL

SELECT 
    dr.id_empresa,
    dr.data_movimentacao,
    CASE dr.tipo_movimentacao 
        WHEN 1 THEN 'RECEITA AVULSA'
        WHEN 2 THEN 'DESPESA OPERACIONAL'
    END as tipo_operacao,
    CASE dr.tipo_movimentacao 
        WHEN 1 THEN 'ENTRADA'
        WHEN 2 THEN 'SAIDA'
    END as tipo_movimentacao,
    dr.descricao,
    dr.valor,
    dr.forma_pagamento,
    dr.status_pagamento,
    dr.registro_ativo
FROM sis_despesa_receita dr
WHERE dr.registro_ativo = TRUE;

-- VIEW: Estoque Atual por Empresa
CREATE OR REPLACE VIEW vw_estoque_empresa AS
SELECT 
    e.id_empresa,
    e.nome_fantasia as empresa,
    p.id_produto,
    p.nome as produto,
    p.modelo,
    cat.nome as categoria,
    COALESCE(compras.total_comprado, 0) as total_comprado,
    COALESCE(vendas.total_vendido, 0) as total_vendido,
    COALESCE(compras.total_comprado, 0) - COALESCE(vendas.total_vendido, 0) as estoque_atual,
    COALESCE(compras.valor_medio_compra, 0) as custo_medio_unitario
FROM sis_empresa e
CROSS JOIN sis_produto p
LEFT JOIN sis_categoria cat ON cat.id_categoria = p.id_categoria
LEFT JOIN (
    SELECT id_empresa, id_produto, 
           SUM(quantidade) as total_comprado,
           AVG(preco_unitario) as valor_medio_compra
    FROM sis_compra
    WHERE registro_ativo = TRUE
    GROUP BY id_empresa, id_produto
) compras ON compras.id_empresa = e.id_empresa AND compras.id_produto = p.id_produto
LEFT JOIN (
    SELECT id_empresa, id_produto, SUM(quantidade) as total_vendido
    FROM sis_venda
    WHERE registro_ativo = TRUE
    GROUP BY id_empresa, id_produto
) vendas ON vendas.id_empresa = e.id_empresa AND vendas.id_produto = p.id_produto
WHERE p.registro_ativo = TRUE 
  AND e.registro_ativo = TRUE
  AND (compras.total_comprado IS NOT NULL OR vendas.total_vendido IS NOT NULL);

-- VIEW: Dashboard Financeiro Mensal
CREATE OR REPLACE VIEW vw_dashboard_mensal AS
WITH vendas_mes AS (
    SELECT 
        id_empresa,
        DATE_TRUNC('month', data_venda) as mes,
        SUM(valor_total) as receita_vendas,
        COUNT(*) as qtd_vendas
    FROM sis_venda
    WHERE registro_ativo = TRUE
    GROUP BY id_empresa, DATE_TRUNC('month', data_venda)
),
compras_mes AS (
    SELECT 
        id_empresa,
        DATE_TRUNC('month', data_compra) as mes,
        SUM(valor_total) as custo_compras,
        COUNT(*) as qtd_compras
    FROM sis_compra
    WHERE registro_ativo = TRUE
    GROUP BY id_empresa, DATE_TRUNC('month', data_compra)
),
despesas_mes AS (
    SELECT 
        id_empresa,
        DATE_TRUNC('month', data_movimentacao) as mes,
        SUM(CASE WHEN tipo_movimentacao = 2 THEN valor ELSE 0 END) as despesas_operacionais,
        SUM(CASE WHEN tipo_movimentacao = 1 THEN valor ELSE 0 END) as outras_receitas
    FROM sis_despesa_receita
    WHERE registro_ativo = TRUE
    GROUP BY id_empresa, DATE_TRUNC('month', data_movimentacao)
)
SELECT 
    COALESCE(v.id_empresa, c.id_empresa, d.id_empresa) as id_empresa,
    COALESCE(v.mes, c.mes, d.mes) as mes,
    COALESCE(v.receita_vendas, 0) as receita_vendas,
    COALESCE(c.custo_compras, 0) as custo_compras,
    COALESCE(d.despesas_operacionais, 0) as despesas_operacionais,
    COALESCE(d.outras_receitas, 0) as outras_receitas,
    COALESCE(v.receita_vendas, 0) - COALESCE(c.custo_compras, 0) as lucro_bruto,
    (COALESCE(v.receita_vendas, 0) - COALESCE(c.custo_compras, 0) - COALESCE(d.despesas_operacionais, 0) + COALESCE(d.outras_receitas, 0)) as lucro_liquido,
    COALESCE(v.qtd_vendas, 0) as quantidade_vendas,
    COALESCE(c.qtd_compras, 0) as quantidade_compras
FROM vendas_mes v
FULL OUTER JOIN compras_mes c ON c.id_empresa = v.id_empresa AND c.mes = v.mes
FULL OUTER JOIN despesas_mes d ON d.id_empresa = COALESCE(v.id_empresa, c.id_empresa) AND d.mes = COALESCE(v.mes, c.mes);

-- VIEW: Produtos Mais Vendidos
CREATE OR REPLACE VIEW vw_produtos_mais_vendidos AS
SELECT 
    v.id_empresa,
    e.nome_fantasia as empresa,
    p.id_produto,
    p.nome as produto,
    p.modelo,
    COUNT(v.id_venda) as total_vendas,
    SUM(v.quantidade) as total_unidades_vendidas,
    SUM(v.valor_total) as receita_total,
    AVG(v.margem_lucro) as margem_media,
    MAX(v.data_venda) as ultima_venda
FROM sis_venda v
JOIN sis_produto p ON p.id_produto = v.id_produto
JOIN sis_empresa e ON e.id_empresa = v.id_empresa
WHERE v.registro_ativo = TRUE
GROUP BY v.id_empresa, e.nome_fantasia, p.id_produto, p.nome, p.modelo
ORDER BY total_unidades_vendidas DESC;

-- VIEW: Módulos do Usuário (facilitador)
CREATE OR REPLACE VIEW vw_usuario_modulos AS
SELECT 
	u.id_usuario,
	u.nome_usuario,
	u.email,
	m.id_modulo,
	m.nome as modulo_nome,
	m.codigo as modulo_codigo,
	m.descricao as modulo_descricao,
	m.icone as modulo_icone,
	m.rota as modulo_rota,
	m.ordem as modulo_ordem,
	um.registro_ativo as tem_acesso
FROM sis_usuario u
CROSS JOIN sis_modulo m
LEFT JOIN sis_usuario_modulo um ON um.id_usuario = u.id_usuario AND um.id_modulo = m.id_modulo AND um.registro_ativo = TRUE
WHERE u.registro_ativo = TRUE
  AND m.ativo = TRUE
ORDER BY u.id_usuario, m.ordem;
