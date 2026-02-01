-- Criar pessoa física
INSERT INTO sis_pessoa (nome, tipo_pessoa, cpf_cnpj, email, telefone, registro_ativo)
VALUES ('Administrador do Sistema', 1, '12345678900', 'admin@proximopasso.com', '11999999999', TRUE)
RETURNING id_pessoa;

WITH pessoa_criada AS (
    INSERT INTO sis_pessoa (nome, tipo_pessoa, cpf_cnpj, email, telefone, registro_ativo)
    VALUES ('Administrador do Sistema', 1, '12345678900', 'admin@proximopasso.com', '11999999999', TRUE)
    RETURNING id_pessoa
)
INSERT INTO sis_usuario (id_pessoa, nome_usuario, email, senha, registro_ativo)
SELECT 
    id_pessoa,
    'admin',
    'admin@proximopasso.com',
    '$2a$10$vq224tlx8ZyewrSMP0Ln3uUNJf63TZZc.vquthZpymigkaLnZGQBG',
    TRUE
FROM pessoa_criada;

-- Verificar se foi criado
SELECT u.id_usuario, u.nome_usuario, u.email, p.nome
FROM sis_usuario u
JOIN sis_pessoa p ON p.id_pessoa = u.id_pessoa
WHERE u.email = 'admin@proximopasso.com';
