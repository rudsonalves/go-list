# Swagger da GoList

Esta pasta contém a especificação OpenAPI da API.

Arquivo principal:

- `openapi.yaml`

## Escopo atual

No momento, a documentação cobre os endpoints funcionais:

- `POST /users` (criar usuário)
- `POST /auth/login` (login)

## Como visualizar

### Swagger UI local

Inicie a interface usando Docker Compose:

```bash
make swagger-up
```

Depois abra: http://localhost:8081

Para acompanhar os logs ou encerrar a interface:

```bash
make swagger-logs
make swagger-down
```

O serviço monta `openapi.yaml` em modo somente leitura e não altera nem adiciona
dependências à aplicação Go. Ele também pertence ao profile `docs`, portanto não é
iniciado junto com os serviços padrão do projeto.

### Swagger Editor (web)

1. Abra https://editor.swagger.io/
2. Cole o conteúdo de `docs/swagger/openapi.yaml`

## Observações

- Respostas de sucesso seguem envelope `data`.
- Respostas de erro seguem envelope `error` com `code` e `message`.
- A API inclui/propaga `X-Request-ID` em respostas.
