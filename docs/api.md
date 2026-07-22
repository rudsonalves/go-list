# GoList API (Markdown)

Documentação funcional da API GoList com foco nos endpoints que estão operacionais no momento.

## Base URL

- Local: `http://localhost:8080`

## Endpoints cobertos

- `POST /users` - Criar usuário
- `POST /auth/login` - Login

## Padrão de resposta

Sucesso:

```json
{
  "data": {}
}
```

Erro:

```json
{
  "error": {
    "code": "BAD_REQUEST",
    "message": "mensagem de erro",
    "request_id": "opcional",
    "details": [
      {
        "field": "email",
        "message": "invalid email format"
      }
    ]
  }
}
```

## Request ID

- Header opcional de entrada: `X-Request-ID`
- A API sempre responde com `X-Request-ID`
- Em respostas de erro, o campo `error.request_id` pode ser retornado

## 1) Criar usuário

`POST /users`

Cria um novo usuário.

### Body

```json
{
  "name": "Ada Lovelace",
  "email": "ada@example.com",
  "password": "secure123"
}
```

### Regras de validação

- `name`: obrigatório
- `email`: obrigatório e formato válido
- `password`: mínimo 8 e máximo 72 caracteres

### Resposta 201

```json
{
  "data": {
    "id": "9764ef1d-ae2e-4ba2-a92a-d81a7d4894aa",
    "name": "Ada Lovelace",
    "email": "ada@example.com"
  }
}
```

### Erros possíveis

- `400 BAD_REQUEST`
  - body JSON inválido (`invalid request body`)
  - violação de validação (`invalid input` + `details`)
- `409 CONFLICT`
  - email já cadastrado (`email already exists`)
- `500 INTERNAL_ERROR`
  - erro interno (`Erro interno do servidor.`)

### Exemplo curl

```bash
curl -i -X POST "http://localhost:8080/users" \
  -H "Content-Type: application/json" \
  -H "X-Request-ID: req-001" \
  -d '{
    "name": "Ada Lovelace",
    "email": "ada@example.com",
    "password": "secure123"
  }'
```

## 2) Login

`POST /auth/login`

Autentica por email, senha e identificador de cliente e retorna os tokens de acesso e renovação.

### Body

```json
{
  "email": "ada@example.com",
  "password": "secure123",
  "client_id": "golist-swagger"
}
```

### Campos

- `email`: obrigatório
- `password`: obrigatório
- `client_id`: obrigatório — identificador do cliente configurado na API (ex.: `golist-mobile`, `golist-swagger`)

### Resposta 200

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

### Erros possíveis

- `400 BAD_REQUEST`
  - body JSON inválido (`invalid request body`)
- `401 UNAUTHORIZED`
  - credenciais inválidas (`invalid email or password`)
  - cliente não autorizado (`client not allowed`)
  - header de resposta: `WWW-Authenticate: Bearer`
- `500 INTERNAL_ERROR`
  - erro interno (`Erro interno do servidor.`)

### Exemplo curl

```bash
curl -i -X POST "http://localhost:8080/auth/login" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "ada@example.com",
    "password": "secure123",
    "client_id": "golist-swagger"
  }'
```

## 3) Renovar autenticação

`POST /auth/refresh`

Recebe um refresh token ativo e devolve um novo access token.

```json
{
  "refresh_token": "opaque.refresh.token"
}
```

### Resposta 200

```json
{
  "data": {
    "access_token": "new.access.jwt.token",
    "token_type": "Bearer",
    "expires_in": 900
  }
}
```

Refresh token inexistente, expirado ou revogado produz `401 UNAUTHORIZED`.

## 4) Logout

`POST /auth/logout`

Revoga o refresh token apresentado e devolve `204 No Content`. A operação é idempotente.

```json
{
  "refresh_token": "opaque.refresh.token"
}
```

## Códigos de erro padrão

- `BAD_REQUEST`
- `UNAUTHORIZED`
- `FORBIDDEN`
- `NOT_FOUND`
- `CONFLICT`
- `INTERNAL_ERROR`

## Swagger/OpenAPI

Para documentação interativa:

- Arquivo OpenAPI: `docs/swagger/openapi.yaml`
- Guia Swagger: `docs/swagger/README.md`
