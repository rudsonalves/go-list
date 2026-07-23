# GoList API

This document describes only the routes registered by the current
implementation. The target product is described in `docs/projeto.md`, and known
gaps are tracked in `docs/pendencias.md`.

## Base URL and conventions

- Local URL: `http://localhost:8080`
- JSON success envelope: `{"data": ...}`
- JSON error envelope: `{"error":{"code":"...","message":"..."}}`
- `X-Request-ID` is accepted and returned by the API.

Protected routes require `Authorization: Bearer <access_token>`.

## Implemented endpoints

| Method | Route | Authentication | Purpose |
| --- | --- | --- | --- |
| POST | `/users` | Public | Register a user |
| POST | `/auth/login` | Public | Issue access and refresh tokens |
| POST | `/auth/refresh` | Public | Issue a new access token |
| POST | `/auth/logout` | Public | Revoke a refresh token |
| GET | `/lists` | Bearer | List the current user's lists |
| POST | `/lists` | Bearer | Create a list |
| GET | `/lists/{id}` | Bearer | Read an accessible list |
| POST | `/lists/{id}/items` | Bearer | Add an item |
| PATCH | `/items/{id}` | Bearer | Update an item |

## Main request bodies

### Register

```json
{
  "name": "Ada Lovelace",
  "email": "ada@example.com",
  "password": "secure123"
}
```

The name is required, the email must be valid, and the password must contain
between 8 and 72 characters.

### Login

```json
{
  "email": "ada@example.com",
  "password": "secure123",
  "client_id": "golist-swagger"
}
```

The response contains a JWT access token and an opaque persisted refresh token.

### Refresh and logout

```json
{
  "refresh_token": "opaque.refresh.token"
}
```

Refresh returns a new access token. The current implementation does not rotate
the refresh token. Logout returns `204 No Content` and is idempotent.

### Create a list

```json
{
  "name": "Weekly groceries"
}
```

The authenticated user becomes the list owner.

### Create an item

```json
{
  "description": "Coffee",
  "quantity": 2
}
```

The item starts with the `pending` status. Only owners and editors can create
items.

### Update an item

```json
{
  "description": "Coffee beans",
  "quantity": 1,
  "status": "purchased"
}
```

Accepted statuses are `pending` and `purchased`. The current handler expects all
three editable fields; partial PATCH semantics are still pending definition.

## Roles

| Role | Read list/items | Create/update/delete items | Update/delete list |
| --- | --- | --- | --- |
| `viewer` | Yes | No | No |
| `editor` | Yes | Yes | No |
| `owner` | Yes | Yes | Yes |

Some permissions are already represented in the domain even though their HTTP
endpoints have not been implemented yet.

## OpenAPI

- Specification: `docs/swagger/openapi.yaml`
- Local UI: `make swagger-up ENV=dev`

The OpenAPI file covers authentication but still needs list and item contracts.
That known divergence is tracked in `docs/pendencias.md`.
