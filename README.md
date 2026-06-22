# Users API

API REST para gerenciamento de usuários feita em Go com persistência em SQLite.

Esse projeto faz parte da minha jornada aprendendo Go — estou desenvolvendo vários projetos com a linguagem para consolidar os conhecimentos e montar portfólio.

## O que aprendi aqui

Durante o desenvolvimento travei num erro que não esperava: o driver `go-sqlite3` exige CGO ativado e GCC instalado, o que no Windows dá um baita trabalho. Resolvi trocando para o `modernc.org/sqlite`, que é escrito em Go puro e funcionou sem configuração nenhuma.

## Tecnologias

- Go 1.22+
- SQLite (`modernc.org/sqlite`)
- UUID (`github.com/google/uuid`)

## Como rodar

```bash
git clone https://github.com/seu-usuario/users-api.git
cd users-api
go mod tidy
go run .
```

Servidor sobe em `http://localhost:8080`.

## Endpoints

- `GET /users` — lista todos os usuários
- `GET /users/{id}` — busca por ID
- `POST /users` — cria usuário
- `PUT /users/{id}` — atualiza usuário
- `DELETE /users/{id}` — remove usuário