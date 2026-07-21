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

Autentica por email e senha e retorna token de acesso Bearer.

### Body

```json
{
  "email": "ada@example.com",
  "password": "secure123"
}
```

### Resposta 200

```json
{
  "data": {
    "access_token": "access.jwt.token",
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
  - header de resposta: `WWW-Authenticate: Bearer`
- `500 INTERNAL_ERROR`
  - erro interno (`Erro interno do servidor.`)

### Exemplo curl

```bash
curl -i -X POST "http://localhost:8080/auth/login" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "ada@example.com",
    "password": "secure123"
  }'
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