
UPDATE sis_usuario
SET senha = '$2a$10$vq224tlx8ZyewrSMP0Ln3uUNJf63TZZc.vquthZpymigkaLnZGQBG'
WHERE email = 'admin@proximopasso.com';

-- Verificar se foi atualizado
SELECT 
    u.id_usuario, 
    u.nome_usuario, 
    u.email,
    LEFT(u.senha, 20) || '...' as senha_hash
FROM sis_usuario u
WHERE u.email = 'admin@proximopasso.com';

