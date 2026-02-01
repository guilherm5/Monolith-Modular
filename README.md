# 🚀 Próximo Passo - Backend API

Backend da aplicação de gestão empresarial (ERP) desenvolvido em **Go** com arquitetura **Modular Monolith**.

## 📋 Índice

- [Sobre o Projeto](#sobre-o-projeto)
- [Arquitetura](#arquitetura)
- [Tecnologias](#tecnologias)
- [Pré-requisitos](#pré-requisitos)
- [Instalação](#instalação)
- [Configuração](#configuração)
- [Executando](#executando)
- [Estrutura do Projeto](#estrutura-do-projeto)
- [API Endpoints](#api-endpoints)
- [Autenticação](#autenticação)
- [Documentação](#documentação)
- [Contribuindo](#contribuindo)

## 🎯 Sobre o Projeto

Sistema de gestão empresarial completo com módulos para:
- **Autenticação** - Login e gerenciamento de usuários
- **Produtos** - Cadastro e gestão de produtos e categorias
- **Compras** - Registro de compras e controle de estoque
- **Vendas** - Registro de vendas e cálculo de margem de lucro
- **Empresas** - Gestão de empresas e configurações
- **Financeiro** - Controle de despesas e receitas
- **Dashboard** - Métricas e indicadores consolidados

## 🏗️ Arquitetura

O projeto utiliza **Modular Monolith** (Monolito Modular), uma arquitetura que organiza o código por **domínios de negócio** em vez de camadas técnicas.

### Vantagens

- ✅ **Organização por domínio** - Todo código relacionado está junto
- ✅ **Alta coesão, baixo acoplamento** - Módulos independentes
- ✅ **Fácil manutenção** - Encontrar código é simples
- ✅ **Escalável** - Adicionar novos módulos sem afetar existentes
- ✅ **Preparado para evolução** - Pode migrar para microserviços no futuro
- ✅ **Stateless** - Pronto para escala horizontal com load balancer

### Estrutura de um Módulo

Cada módulo segue o padrão:

```
modules/[nome]/
├── module.go       # Factory - inicializa o módulo
├── models.go       # Estruturas de dados
├── repository.go   # Acesso ao banco (SQL puro)
├── service.go       # Lógica de negócio
├── handler.go       # Controllers HTTP
└── routes.go        # Definição de rotas
```

**Fluxo:** `routes.go → handler.go → service.go → repository.go → database`

## 🛠️ Tecnologias

- **[Go](https://go.dev/)** 1.21+ - Linguagem
- **[Gin](https://gin-gonic.com/)** - Framework HTTP
- **[PostgreSQL](https://www.postgresql.org/)** - Banco de dados (SQL puro, sem ORM)
- **[JWT](https://github.com/golang-jwt/jwt)** - Autenticação stateless
- **[Zap](https://github.com/uber-go/zap)** - Logger estruturado
- **[bcrypt](https://pkg.go.dev/golang.org/x/crypto/bcrypt)** - Hash de senhas
- **[godotenv](https://github.com/joho/godotenv)** - Variáveis de ambiente

## 📦 Pré-requisitos

- Go 1.21 ou superior
- PostgreSQL 14 ou superior
- Git

## 🚀 Instalação

### 1. Clone o repositório

```bash
git clone https://github.com/seu-usuario/proximo-passo.git
cd proximo-passo/backend
```

### 2. Instale as dependências

```bash
go mod download
```

### 3. Configure o banco de dados

Crie um banco PostgreSQL e execute as migrations:

```bash
# Conecte ao PostgreSQL
psql -U postgres

# Crie o banco
CREATE DATABASE plan_action;

# Execute a migration (ajuste o caminho conforme necessário)
\i ../database/migration_0001.sql
```

## ⚙️ Configuração

### Variáveis de Ambiente

Crie um arquivo `.env` na raiz do backend:

```env
# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=sua_senha
DB_NAME=plan_action
DB_SSLMODE=disable

# Server
PORT=8080
GIN_MODE=debug

# JWT
JWT_SECRET=seu_secret_super_seguro_aqui
JWT_EXPIRATION_HOURS=24
```

> ⚠️ **Importante:** Nunca commite o arquivo `.env` com credenciais reais!

## ▶️ Executando

### Modo Desenvolvimento

```bash
go run cmd/server/main.go
```

O servidor estará disponível em: `http://localhost:8080`

### Build para Produção

```bash
# Build
go build -o bin/server cmd/server/main.go

# Executar
./bin/server
```

### Health Check

Teste se o servidor está rodando:

```bash
curl http://localhost:8080/health
```

Resposta esperada:
```json
{
  "status": "ok",
  "message": "API Próximo Passo está funcionando!"
}
```

## 📁 Estrutura do Projeto

```
backend/
├── cmd/
│   └── server/
│       └── main.go          # Ponto de entrada
│
├── modules/                 # 🎯 Módulos de negócio
│   ├── auth/               # Autenticação
│   ├── produto/            # Produtos
│   ├── compra/             # Compras
│   ├── venda/              # Vendas
│   ├── empresa/            # Empresas
│   ├── financeiro/         # Financeiro
│   └── dashboard/          # Dashboard
│
├── pkg/                     # 📚 Código compartilhado
│   ├── config/              # Configurações
│   ├── database/            # Conexão PostgreSQL
│   ├── logger/              # Zap logger
│   ├── middleware/          # Middlewares (auth, logging)
│   └── utils/               # Utilitários (JWT, hash)
│
├── routes/
│   └── router.go           # Orquestrador de rotas
│
├── scripts/                 # Scripts SQL
├── go.mod
├── go.sum
└── README.md
```

## 🔌 API Endpoints

### Públicos

| Método | Endpoint | Descrição |
|--------|----------|-----------|
| GET | `/health` | Health check |
| POST | `/api/auth/login` | Login de usuário |

### Protegidos (requer JWT)

| Método | Endpoint | Descrição |
|--------|----------|-----------|
| GET | `/api/auth/me` | Dados do usuário logado |
| GET | `/api/dashboard` | Métricas do dashboard |
| GET | `/api/produtos` | Listar produtos |
| POST | `/api/produtos` | Criar produto |
| GET | `/api/compras` | Listar compras |
| POST | `/api/compras` | Criar compra |
| GET | `/api/vendas` | Listar vendas |
| POST | `/api/vendas` | Criar venda |
| GET | `/api/empresas` | Listar empresas |
| POST | `/api/empresas` | Criar empresa |
| GET | `/api/financeiro` | Listar movimentações |
| POST | `/api/financeiro` | Criar movimentação |

> 📖 Para documentação completa das rotas, veja `docs/`

## 🔐 Autenticação

O sistema usa **JWT (JSON Web Token)** para autenticação stateless.

### Fluxo de Autenticação

1. **Login:** Envie email e senha para `/api/auth/login`
2. **Receba:** Token JWT no response
3. **Use:** Adicione o header em todas as requisições protegidas:

```
Authorization: Bearer <seu_token_aqui>
```

### Exemplo de Login

```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "usuario@example.com",
    "senha": "sua_senha"
  }'
```

**Response:**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "usuario": {
    "id_usuario": 1,
    "nome_usuario": "João",
    "email": "usuario@example.com"
  }
}
```

### Exemplo de Rota Protegida

```bash
curl http://localhost:8080/api/auth/me \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

## 📚 Documentação

Documentação adicional disponível em `docs/`:

- `ARCHITECTURE.md` - Visão geral da arquitetura
- `MODULAR_ARCHITECTURE.md` - Detalhes da arquitetura modular
- `ESTRUTURA.md` - Estrutura de pastas
- `LOGGING.md` - Sistema de logs

## 🧪 Testando

### Com cURL

```bash
# Health check
curl http://localhost:8080/health

# Login
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@example.com","senha":"senha123"}'
```

### Com Postman/Insomnia

Importe a collection (se disponível) ou crie manualmente as requisições.

## 🚀 Deploy

### Preparação

1. Configure variáveis de ambiente no servidor
2. Execute migrations no banco de produção
3. Build do binário:

```bash
GOOS=linux GOARCH=amd64 go build -o bin/server cmd/server/main.go
```

### Escalabilidade

O sistema é **stateless** e está preparado para:

- ✅ Múltiplas instâncias atrás de load balancer
- ✅ Auto-scaling horizontal
- ✅ Deploy sem downtime (rolling deployment)

**Requisitos:**
- Mesmo `JWT_SECRET` em todas as instâncias
- Banco de dados compartilhado (PostgreSQL)
- Load balancer (ALB/NLB na AWS)

## 🤝 Contribuindo

1. Fork o projeto
2. Crie uma branch para sua feature (`git checkout -b feature/AmazingFeature`)
3. Commit suas mudanças (`git commit -m 'Add some AmazingFeature'`)
4. Push para a branch (`git push origin feature/AmazingFeature`)
5. Abra um Pull Request

## 📝 Convenções

- **Handlers**: Lidam apenas com HTTP (request/response)
- **Services**: Contêm lógica de negócio
- **Repositories**: Acessam banco de dados (SQL puro)
- **Models**: Estruturas de dados
- **Middleware**: Interceptam requisições (auth, logging)

## 📄 Licença

Este projeto está sob a licença MIT. Veja o arquivo `LICENSE` para mais detalhes.

## 👤 Autor

**Seu Nome**

- GitHub: @guilherm5
- LinkedIn: https://linkedin.com/in/guilherm5](https://www.linkedin.com/in/guilherme-rodrigues5/

## 🙏 Agradecimentos

- Comunidade Go
- Gin Framework
- Todos os mantenedores das dependências utilizadas

---

⭐ Se este projeto foi útil, considere dar uma estrela!

