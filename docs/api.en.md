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

Authenticates with email, password, and a client identifier and returns access and refresh tokens.

### Body

```json
{
  "email": "ada@example.com",
  "password": "secure123",
  "client_id": "golist-swagger"
}
```

### Fields

- `email`: required
- `password`: required
- `client_id`: required — identifier of a client configured in the API (e.g. `golist-mobile`, `golist-swagger`)

### 200 response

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

### Possible errors

- `400 BAD_REQUEST`
  - invalid JSON body (`invalid request body`)
- `401 UNAUTHORIZED`
  - invalid credentials (`invalid email or password`)
  - unauthorized client (`client not allowed`)
  - response header: `WWW-Authenticate: Bearer`
- `500 INTERNAL_ERROR`
  - internal failure (`Erro interno do servidor.`)

### curl example

```bash
curl -i -X POST "http://localhost:8080/auth/login" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "ada@example.com",
    "password": "secure123",
    "client_id": "golist-swagger"
  }'
```

## 3) Refresh authentication

`POST /auth/refresh`

Accepts an active refresh token and returns a new access token.

```json
{
  "refresh_token": "opaque.refresh.token"
}
```

### 200 response

```json
{
  "data": {
    "access_token": "new.access.jwt.token",
    "token_type": "Bearer",
    "expires_in": 900
  }
}
```

An unknown, expired, or revoked refresh token produces `401 UNAUTHORIZED`.

## 4) Logout

`POST /auth/logout`

Revokes the presented refresh token and returns `204 No Content`. The operation is idempotent.

```json
{
  "refresh_token": "opaque.refresh.token"
}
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
