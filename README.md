# Go-ecommerce

![Go 1.26](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-4169E1?logo=postgresql&logoColor=white)
[![Licença MIT](https://img.shields.io/badge/licen%C3%A7a-MIT-green)](LICENSE)

API REST de e-commerce em Go, feita para aprender a linguagem e validar uma
arquitetura em camadas antes de usá-la em projeto de trabalho. Cobre catálogo de
produtos e cadastro de usuários, com PostgreSQL e migrations versionadas.

## Sumário

1. [Funcionalidades](#funcionalidades)
2. [Início rápido](#início-rápido)
3. [Stack](#stack)
4. [Arquitetura](#arquitetura)
5. [Endpoints](#endpoints)
6. [Como rodar](#como-rodar)
7. [Testes no Postman](#testes-no-postman)
8. [Próximos passos](#próximos-passos)
9. [Licença](#licença)

## Funcionalidades

- CRUD de produtos: listar, buscar pelo id, criar, atualizar e remover. Produto
  inexistente responde 404; corpo inválido ou sem os campos obrigatórios, 400.
- Cadastro de usuário, com a senha salva como hash bcrypt.
- Schema e seed versionados com `golang-migrate`, cada migration com `up` e `down`.
- CORS aberto, com resposta aos preflights, para chamadas feitas do navegador.
- Porta configurável pela variável `PORT` (padrão 8080).
- Coleção do Postman com asserções para o `/ping` e o CRUD de produtos, que
  também roda pela linha de comando com o Newman.

## Início rápido

Com Go 1.26+, um banco vazio no PostgreSQL e o CLI do `golang-migrate` (veja os
pré-requisitos em [Como rodar](#como-rodar)):

```bash
git clone https://github.com/jvS0uzx/Go-ecommerce.git
cd Go-ecommerce
export DATABASE_URL="postgres://usuario:senha@localhost:5432/ecommerce?sslmode=disable"
echo "DATABASE_URL=$DATABASE_URL" > .env
migrate -path migrations -database "$DATABASE_URL" up
go run ./cmd/api
```

Em outro terminal:

```bash
curl http://localhost:8080/ping
curl http://localhost:8080/produtos
```

O `/ping` responde `{"message":"pong! API respondendo.","status":"success"}`, e
`/produtos` devolve os 12 produtos do seed.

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
cmd/api/main.go          monta as dependências e sobe o servidor (porta via PORT, padrão 8080)
internal/config          conexão com o banco
internal/handler         rotas e handlers HTTP
internal/service         regras de negócio
internal/repository      acesso ao banco
internal/model           structs de Produto e Usuário
migrations/              schema e seed de produtos, versionados (up e down)
postman/                 coleção e ambiente de testes do Postman
```

## Endpoints

| Método | Rota             | O que faz                                                    |
|--------|------------------|--------------------------------------------------------------|
| GET    | `/ping`          | Verifica se a API está respondendo                           |
| GET    | `/produtos`      | Lista até 50 produtos do catálogo                            |
| GET    | `/produtos/{id}` | Busca um produto pelo `article_id` (404 se não existir)      |
| POST   | `/produtos`      | Cria um produto; `article_id` e `prod_name` são obrigatórios |
| PUT    | `/produtos/{id}` | Atualiza um produto; o id da URL prevalece sobre o do corpo  |
| DELETE | `/produtos/{id}` | Remove um produto (204, ou 404 se não existir)               |
| POST   | `/users`         | Cadastra um usuário; a senha é salva como hash bcrypt        |

Exemplo de cadastro:

```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"email": "ana@exemplo.com", "password": "uma-senha-forte"}'
```

Resposta: `201 Created` com `{"mensagem": "Usuário criado com sucesso!"}`.

## Como rodar

Pré-requisitos: Go 1.26+, um PostgreSQL acessível e o CLI do `golang-migrate`.
O CLI, com suporte a PostgreSQL, pode ser instalado pelo próprio Go:

```bash
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

1. Crie o `.env` na raiz com a URL do banco:

   ```env
   DATABASE_URL=postgres://usuario:senha@localhost:5432/ecommerce?sslmode=disable
   ```

   A API lê esse arquivo ao iniciar e encerra com erro se ele não existir.

2. Aplique as migrations. O `migrate` não lê o `.env`, então exporte a mesma URL
   no terminal antes:

   ```bash
   export DATABASE_URL="postgres://usuario:senha@localhost:5432/ecommerce?sslmode=disable"
   migrate -path migrations -database "$DATABASE_URL" up
   ```

   A segunda migration (`000002_seed_products`) insere 12 produtos do dataset,
   o suficiente para a API responder e a coleção do Postman passar num banco
   vazio. Produtos que já existirem no banco não são alterados.

3. Suba a API:

   ```bash
   go run ./cmd/api
   ```

   A API sobe na porta 8080. Para usar outra, defina `PORT`; a coleção do
   Postman assume a 8085:

   ```bash
   PORT=8085 go run ./cmd/api
   ```

O dataset de produtos usado nos testes é o
[Qdrant/hm_ecommerce_products](https://huggingface.co/datasets/Qdrant/hm_ecommerce_products).

## Testes no Postman

A pasta `postman/` traz a coleção **Go-ecommerce - CRUD de Produtos** e o
ambiente **Local - Go-ecommerce**. As requisições cobrem o CRUD completo e cada
uma tem asserções em `pm.test` (status, corpo e tempo de resposta).

| Variável        | Valor padrão            | Uso                                          |
|-----------------|-------------------------|----------------------------------------------|
| `baseUrl`       | `http://localhost:8085` | Endereço da API                              |
| `produtoId`     | `0108775015`            | Produto que já existe no banco (busca por id)|
| `novoProdutoId` | `9990000001`            | Produto criado, editado e removido no fluxo  |

`produtoId` vem do seed das migrations; se o seu banco não o tiver, troque pelo
`article_id` de algum produto existente. As requisições de criar, atualizar e remover
dependem da ordem, então rode a coleção inteira pelo Collection Runner.

### Postman desktop (local)

1. Suba a API com `PORT=8085 go run ./cmd/api`.
2. No Postman, **Import** e selecione os dois arquivos de `postman/`.
3. Selecione o ambiente **Local - Go-ecommerce** no canto superior direito.
4. Abra a coleção, clique em **Run** e execute. Os resultados aparecem na aba
   **Test Results** de cada requisição e no resumo do Runner.

### Postman web (go.postman.co)

O navegador não consegue chamar `localhost` direto do site do Postman. É
preciso o **Postman Agent**, um processo local que repassa as requisições.

1. Baixe e rode o Postman Agent (<https://www.postman.com/downloads/postman-agent/>).
   No Linux, extraia o pacote e execute o binário `Postman Agent`; ele escuta na
   porta 10533.
2. No Postman web, no rodapé, troque o agente para **Desktop Agent** (o seletor
   em **Auto-select** também funciona quando o agente está rodando).
3. Suba a API com `PORT=8085 go run ./cmd/api`. A API já responde aos
   preflights de CORS, que o navegador exige.
4. Importe os arquivos de `postman/`, selecione o ambiente e rode a coleção
   como no desktop.

### Linha de comando (Newman)

Para rodar sem interface, com o mesmo resultado do Runner:

```bash
npx newman run postman/Go-ecommerce.postman_collection.json \
  -e postman/Go-ecommerce.postman_environment.json
```

## Próximos passos

Login com JWT, middleware de autenticação nas rotas de produto e empacotamento
com Docker. O plano completo está em [`roadmap.md`](roadmap.md).

## Licença

[MIT](LICENSE). Feito por João Vitor Bomfim de Souza ([@jvS0uzx](https://github.com/jvS0uzx)).
