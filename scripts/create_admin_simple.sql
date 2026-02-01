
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

-- Criar Pessoa
INSERT INTO sis_pessoa (nome, tipo_pessoa, email, registro_ativo)
VALUES ('Administrador', 1, 'admin@proximopasso.com', TRUE);

-- Criar Usuário
INSERT INTO sis_usuario (id_pessoa, nome_usuario, email, senha, registro_ativo)
SELECT 
    id_pessoa,
    'admin',
    'admin@proximopasso.com',
    '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy',
    TRUE
FROM sis_pessoa
WHERE email = 'admin@proximopasso.com';

INSERT INTO sis_usuario_modulo (id_usuario, id_modulo, registro_ativo)
SELECT 
    u.id_usuario,
    m.id_modulo,
    TRUE
FROM sis_usuario u
CROSS JOIN sis_modulo m
WHERE u.nome_usuario = 'admin'
  AND m.ativo = TRUE;
