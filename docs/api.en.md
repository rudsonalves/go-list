# GoList API (Markdown)

Functional API documentation for GoList focused on the endpoints currently working in production flow.

## Base URL

- Local: `http://localhost:8080`

## Covered endpoints

- `POST /users` - Create user
- `POST /auth/login` - Login

## Response format

Success:

```json
{
  "data": {}
}
```

Error:

```json
{
  "error": {
    "code": "BAD_REQUEST",
    "message": "error message",
    "request_id": "optional",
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

- Optional request header: `X-Request-ID`
- The API always responds with `X-Request-ID`
- On error responses, `error.request_id` may be present

## 1) Create user

`POST /users`

Creates a new user.

### Body

```json
{
  "name": "Ada Lovelace",
  "email": "ada@example.com",
  "password": "secure123"
}
```

### Validation rules

- `name`: required
- `email`: required and must be a valid email format
- `password`: minimum 8 and maximum 72 characters

### 201 response

```json
{
  "data": {
    "id": "9764ef1d-ae2e-4ba2-a92a-d81a7d4894aa",
    "name": "Ada Lovelace",
    "email": "ada@example.com"
  }
}
```

### Possible errors

- `400 BAD_REQUEST`
  - invalid JSON body (`invalid request body`)
  - validation violations (`invalid input` + `details`)
- `409 CONFLICT`
  - email already exists (`email already exists`)
- `500 INTERNAL_ERROR`
  - internal failure (`Erro interno do servidor.`)

### curl example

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

Authenticates with email and password and returns a Bearer access token.

### Body

```json
{
  "email": "ada@example.com",
  "password": "secure123"
}
```

### 200 response

```json
{
  "data": {
    "access_token": "access.jwt.token",
    "token_type": "Bearer",
    "expires_in": 900
  }
}
```

### Possible errors

- `400 BAD_REQUEST`
  - invalid JSON body (`invalid request body`)
- `401 UNAUTHORIZED`
  - invalid credentials (`invalid email or password`)
  - response header: `WWW-Authenticate: Bearer`
- `500 INTERNAL_ERROR`
  - internal failure (`Erro interno do servidor.`)

### curl example

```bash
curl -i -X POST "http://localhost:8080/auth/login" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "ada@example.com",
    "password": "secure123"
  }'
```

## Standard error codes

- `BAD_REQUEST`
- `UNAUTHORIZED`
- `FORBIDDEN`
- `NOT_FOUND`
- `CONFLICT`
- `INTERNAL_ERROR`

## Swagger/OpenAPI

For interactive documentation:

- OpenAPI file: `docs/swagger/openapi.yaml`
- Swagger usage guide: `docs/swagger/README.md`