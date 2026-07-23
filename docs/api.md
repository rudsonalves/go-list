# GoList API

Este documento descreve somente os endpoints registrados e operacionais na
implementação atual. O produto-alvo está em `docs/projeto.md` e o backlog está
em `docs/pendencias.md`.

## Base URL e formato

- Local: `http://localhost:8080`
- Requisições e respostas com corpo usam `application/json`.
- Sucessos usam `{"data": ...}`.
- Erros usam `{"error":{"code":"...","message":"..."}}`.
- `X-Request-ID` é aceito na requisição e devolvido na resposta.

Erros podem incluir `request_id` e uma lista `details` com violações por campo.
Os códigos padronizados são `BAD_REQUEST`, `UNAUTHORIZED`, `FORBIDDEN`,
`NOT_FOUND`, `CONFLICT` e `INTERNAL_ERROR`.

## Autenticação

Rotas protegidas exigem:

```http
Authorization: Bearer <access_token>
```

Token ausente, inválido ou expirado resulta em `401 Unauthorized`. Uma operação
não permitida para o papel do membro resulta em `403 Forbidden`.

## Endpoints implementados

| Método | Rota | Autenticação | Resultado |
| --- | --- | --- | --- |
| POST | `/users` | Pública | Cadastra usuário |
| POST | `/auth/login` | Pública | Emite access e refresh token |
| POST | `/auth/refresh` | Pública | Emite novo access token |
| POST | `/auth/logout` | Pública | Revoga refresh token |
| GET | `/lists` | Bearer | Lista as listas do usuário |
| POST | `/lists` | Bearer | Cria lista com o usuário como owner |
| GET | `/lists/{id}` | Bearer | Consulta lista acessível |
| PATCH | `/lists/{id}` | Bearer | Atualiza uma lista |
| DELETE | `/lists/{id}` | Bearer | Remove uma lista |
| POST | `/lists/{id}/items` | Bearer | Adiciona item |
| PATCH | `/items/{id}` | Bearer | Atualiza item |

## Usuários

### `POST /users`

```json
{
  "name": "Ada Lovelace",
  "email": "ada@example.com",
  "password": "secure123"
}
```

Validação: nome obrigatório, e-mail válido e senha entre 8 e 72 caracteres.
Retorna `201 Created`. E-mail duplicado retorna `409 Conflict`.

## Sessão

### `POST /auth/login`

```json
{
  "email": "ada@example.com",
  "password": "secure123",
  "client_id": "golist-swagger"
}
```

Retorna `200 OK`:

```json
{
  "data": {
    "access_token": "access.jwt.token",
    "refresh_token": "opaque.refresh.token",
    "token_type": "Bearer",
    "expires_in": 900
  }
}
```

Credenciais ou `client_id` inválidos retornam `401 Unauthorized`.

### `POST /auth/refresh`

```json
{
  "refresh_token": "opaque.refresh.token"
}
```

Retorna um novo access token. O refresh token atual não é rotacionado.
Token inexistente, expirado ou revogado retorna `401 Unauthorized`.

### `POST /auth/logout`

Recebe o mesmo corpo do refresh e retorna `204 No Content`. A revogação é
idempotente.

## Listas

### `GET /lists`

Retorna `200 OK` com todas as listas das quais o usuário autenticado é membro.

### `POST /lists`

```json
{
  "name": "Compras da semana"
}
```

Retorna `201 Created`. A criação também registra o usuário autenticado como
`owner`.

### `GET /lists/{id}`

Retorna `200 OK` para membros com permissão de leitura. ID inválido retorna
`400 Bad Request`; ausência de permissão retorna `403 Forbidden`.

Resposta de lista:

```json
{
  "data": {
    "id": "9764ef1d-ae2e-4ba2-a92a-d81a7d4894aa",
    "name": "Compras da semana",
    "created_at": "2026-07-23T12:00:00Z",
    "updated_at": "2026-07-23T12:00:00Z"
  }
}
```

### `PATCH /lists/{id}`

Requer o papel `owner`. Atualiza parcialmente a lista:

```json
{
  "name": "Compras do mês"
}
```

O nome é opcional. Um corpo `{}` não altera a lista e devolve seu estado
atual. Quando presente, `name` deve ser uma string não vazia; espaços nas
extremidades são removidos. `null`, tipos diferentes de string e nomes em
branco retornam `400 Bad Request` com detalhes de validação.

Retorna `200 OK` com a lista atualizada. Lista inexistente retorna
`404 Not Found`; usuário sem permissão retorna `403 Forbidden`.

### `DELETE /lists/{id}`

Requer o papel `owner` e retorna `204 No Content`. A remoção também exclui, por
integridade referencial, os itens e memberships associados à lista.

Lista inexistente retorna `404 Not Found`; usuário sem permissão retorna
`403 Forbidden`.

## Itens

### `POST /lists/{id}/items`

Requer papel `owner` ou `editor`.

```json
{
  "description": "Café",
  "quantity": 2
}
```

Retorna `201 Created`; novos itens começam com status `pending`.

### `PATCH /items/{id}`

Requer papel `owner` ou `editor`.

```json
{
  "description": "Café em grãos",
  "quantity": 1,
  "status": "purchased"
}
```

Os status aceitos são `pending` e `purchased`. A implementação atual espera os
três campos no corpo; a semântica de patch parcial ainda será definida.

Resposta de item:

```json
{
  "data": {
    "id": "fdb179e5-d86b-4dc7-831f-37670425a321",
    "list_id": "9764ef1d-ae2e-4ba2-a92a-d81a7d4894aa",
    "description": "Café em grãos",
    "quantity": 1,
    "status": "purchased",
    "created_at": "2026-07-23T12:00:00Z",
    "updated_at": "2026-07-23T12:05:00Z"
  }
}
```

## Papéis e permissões atuais

| Papel | Ler lista/item | Criar/alterar/remover item | Alterar/remover lista |
| --- | --- | --- | --- |
| `viewer` | Sim | Não | Não |
| `editor` | Sim | Sim | Não |
| `owner` | Sim | Sim | Sim |

As operações de alteração e remoção de listas estão disponíveis somente para o
papel `owner`.

## Swagger/OpenAPI

- Especificação: `docs/swagger/openapi.yaml`
- Execução local: `make swagger-up ENV=dev`

O OpenAPI documenta cadastro, autenticação e listas. Os contratos de itens
ainda precisam ser acrescentados; essa divergência está registrada no backlog.
