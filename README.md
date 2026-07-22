# GoList

API HTTP em Go para gerenciamento de listas de compras compartilhadas.

## Visão Geral

A GoList é o projeto base para evolução incremental de uma API realista, cobrindo desde fundamentos HTTP até práticas de produção.

O domínio central inclui:

- usuários;
- listas de compras;
- itens de listas;
- compartilhamento e permissões (etapas futuras);
- eventos e atualizações em tempo real via SSE (etapas futuras).

## Documentação

- Documento principal do projeto: docs/projeto.md
- Documentação da API (Markdown): docs/api.md
- API documentation (English): docs/api.en.md
- Swagger/OpenAPI (login e cadastro): docs/swagger/openapi.yaml
- Guia de uso do Swagger: docs/swagger/README.md
- Guia operacional para agentes de IA: AGENTS.md

## Direção Arquitetural

O projeto segue a estratégia de monólito modular e evolui em camadas:

- transport;
- application;
- domain;
- infrastructure.

Módulos iniciais priorizados:

- users;
- lists;
- items.

Persistência planejada:

- PostgreSQL;
- database/sql;
- migrations versionadas em migrations/.

Regra de banco de dados:

- toda criação e atualização de schema deve ser feita exclusivamente por migrations.

## Testes

Execute a suíte unitária com:

```bash
make test
```

Os testes de integração usam um PostgreSQL exclusivo configurado em `.env.test`.
Crie o arquivo local a partir de `.env.test.example`, inicie o banco e execute:

```bash
docker compose --env-file .env.test up -d --wait postgres
make test-integration
```

A variável `GOLIST_TEST_DATABASE_URL` deve apontar somente para um banco de testes.
Cada teste cria e remove seu próprio schema isolado.

## Contrato de Resposta da API

Padrão esperado para respostas HTTP:

- sucesso: campo data;
- sucesso com contexto adicional: campos data e meta;
- erro: campo error contendo code e message.

## Como Colaborar com IA no Projeto

Para manter consistência técnica, toda contribuição assistida por IA deve:

1. respeitar o escopo do domínio e o contrato HTTP;
2. evitar abstrações prematuras;
3. preferir a biblioteca padrão do Go;
4. justificar dependências externas;
5. atualizar documentação quando o comportamento público mudar;
6. incluir ou ajustar testes da funcionalidade implementada.

## Licença

Este projeto está licenciado sob a GPL-3.0. Consulte o arquivo LICENSE.
