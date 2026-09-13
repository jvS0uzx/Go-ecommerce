# Go-ecommerce

API REST de e-commerce em Go, feita para aprender a linguagem e validar uma
arquitetura em camadas antes de usá-la em projeto de trabalho. Cobre catálogo de
produtos e cadastro de usuários, com PostgreSQL e migrations versionadas.

## Stack

- **Go 1.26** com [`go-chi/chi`](https://github.com/go-chi/chi) para o roteamento
- **PostgreSQL** via `database/sql` e o driver [`lib/pq`](https://github.com/lib/pq)
- **Migrations** com [`golang-migrate`](https://github.com/golang-migrate/migrate)
- **bcrypt** (`golang.org/x/crypto`) para o hash de senha
- **godotenv** para carregar a configuração do `.env`

## Arquitetura

Cada requisição atravessa três camadas, uma por pacote em `internal/`:

```
handler     recebe a requisição HTTP, valida o JSON e escolhe o status
   │
service     regra de negócio (ex.: gerar o hash da senha antes de salvar)
   │
repository  SQL contra o PostgreSQL
```

```
cmd/api/main.go          monta as dependências e sobe o servidor na porta 8080
internal/config          conexão com o banco
internal/handler         rotas e handlers HTTP
internal/service         regras de negócio
internal/repository      acesso ao banco
internal/model           structs de Produto e Usuário
migrations/              schema versionado (up e down)
```

## Endpoints

| Método | Rota        | O que faz                                              |
|--------|-------------|--------------------------------------------------------|
| GET    | `/ping`     | Verifica se a API está respondendo                     |
| GET    | `/produtos` | Lista até 50 produtos do catálogo                      |
| POST   | `/users`    | Cadastra um usuário; a senha é salva como hash bcrypt  |

Exemplo de cadastro:

```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"email": "ana@exemplo.com", "password": "uma-senha-forte"}'
```

Resposta: `201 Created` com `{"mensagem": "Usuário criado com sucesso!"}`.

## Como rodar

Pré-requisitos: Go 1.26+, um PostgreSQL acessível e o CLI do `golang-migrate`.

1. Crie o `.env` na raiz com a URL do banco:

   ```env
   DATABASE_URL=postgres://usuario:senha@localhost:5432/ecommerce?sslmode=disable
   ```

2. Aplique as migrations:

   ```bash
   migrate -path migrations -database "$DATABASE_URL" up
   ```

3. Suba a API:

   ```bash
   go run ./cmd/api
   ```

O dataset de produtos usado nos testes é o
[Qdrant/hm_ecommerce_products](https://huggingface.co/datasets/Qdrant/hm_ecommerce_products).

## Próximos passos

Login com JWT, middleware de autenticação nas rotas de produto e empacotamento
com Docker. O plano completo está em [`roadmap.md`](roadmap.md).

## Licença

[MIT](LICENSE)
