
INSERT INTO public.sis_pessoa (
    nome,
    tipo_pessoa,
    email,
    registro_ativo
) VALUES (
    'Administrador',
    1,
    'admin@proximopasso.com',
    TRUE
) RETURNING id_pessoa;

INSERT INTO public.sis_usuario (
    id_pessoa,
    nome_usuario,
    email,
    senha,
    registro_ativo
) VALUES (
    :id_pessoa,
    'admin',
    'admin@proximopasso.com',
    '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy',
    TRUE
) RETURNING id_usuario;

INSERT INTO public.sis_usuario_modulo (id_usuario, id_modulo, registro_ativo)
SELECT 
    :id_usuario,
    id_modulo,
    TRUE
FROM sis_modulo
WHERE ativo = TRUE
ON CONFLICT (id_usuario, id_modulo) 
DO UPDATE SET registro_ativo = TRUE;

SELECT 
    m.codigo,
    m.nome,
    m.rota,
    CASE WHEN um.id_usuario_modulo IS NOT NULL THEN '✅ TEM ACESSO' ELSE '❌ SEM ACESSO' END as status
FROM sis_modulo m
LEFT JOIN sis_usuario_modulo um ON um.id_modulo = m.id_modulo 
    AND um.id_usuario = :id_usuario
    AND um.registro_ativo = TRUE
WHERE m.ativo = TRUE
ORDER BY m.ordem;

DO $$
DECLARE
    v_id_pessoa BIGINT;
    v_id_usuario BIGINT;
BEGIN
    INSERT INTO public.sis_pessoa (
        nome,
        tipo_pessoa,
        email,
        registro_ativo
    ) VALUES (
        'Administrador',
        1,
        'admin@proximopasso.com',
        TRUE
    ) RETURNING id_pessoa INTO v_id_pessoa;

    INSERT INTO public.sis_usuario (
        id_pessoa,
        nome_usuario,
        email,
        senha,
        registro_ativo
    ) VALUES (
        v_id_pessoa,
        'admin',
        'admin@proximopasso.com',
        '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy',
        TRUE
    ) RETURNING id_usuario INTO v_id_usuario;

    INSERT INTO public.sis_usuario_modulo (id_usuario, id_modulo, registro_ativo)
    SELECT 
        v_id_usuario,
        id_modulo,
        TRUE
    FROM sis_modulo
    WHERE ativo = TRUE
    ON CONFLICT (id_usuario, id_modulo) 
    DO UPDATE SET registro_ativo = TRUE;

    RAISE NOTICE 'Usuário admin criado com sucesso!';
    RAISE NOTICE 'ID Pessoa: %', v_id_pessoa;
    RAISE NOTICE 'ID Usuário: %', v_id_usuario;
    RAISE NOTICE 'Login: admin';
    RAISE NOTICE 'Senha: admin123';
END $$;

SELECT 
    u.id_usuario,
    u.nome_usuario,
    u.email,
    p.nome as nome_completo,
    COUNT(um.id_modulo) as total_modulos_liberados
FROM sis_usuario u
JOIN sis_pessoa p ON p.id_pessoa = u.id_pessoa
LEFT JOIN sis_usuario_modulo um ON um.id_usuario = u.id_usuario AND um.registro_ativo = TRUE
WHERE u.nome_usuario = 'admin'
GROUP BY u.id_usuario, u.nome_usuario, u.email, p.nome;

