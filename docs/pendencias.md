# Pendências do Projeto

Este documento registra o backlog técnico e funcional da GoList. O contrato
implementado está em `docs/api.md`; a visão do produto está em
`docs/projeto.md`.

## Resumo

| Prioridade | Área | Estado |
| --- | --- | --- |
| P0 | Rotação e detecção de reutilização de refresh tokens | Pendente |
| P0 | Timeouts, limites e graceful shutdown | Parcial |
| P0 | Health check e readiness | Pendente |
| P1 | Completar operações de itens | Pendente |
| P1 | Gestão de membros e compartilhamento | Pendente |
| P1 | Sincronizar todo o OpenAPI | Em andamento |
| P1 | Múltiplas origens CORS | Pendente |
| P2 | Operações de conta de usuário | Pendente |
| P2 | Logging estruturado, métricas e CI | Pendente |
| P2 | Autenticação de aplicações clientes | Em decisão |
| P2 | Limpeza de schema e código legado | Concluída |
| P3 | Anexos de itens | Pendente |
| P3 | Eventos e Server-Sent Events | Pendente |

## P0 — Segurança e operação

### Rotação de refresh tokens

O mesmo refresh token permanece válido até expirar ou ser revogado. Falta:

- rotacionar o token após cada renovação;
- relacionar sucessores por família;
- detectar reutilização e revogar toda a família;
- impedir sucessores concorrentes por transação e bloqueio;
- cobrir concorrência, rollback e reutilização em testes de integração.

### Robustez do servidor HTTP

O encerramento causado por `http.ErrServerClosed` já é tratado como normal e a
inicialização passou a retornar erros testáveis. Ainda faltam:

- `ReadHeaderTimeout`, `WriteTimeout` e `IdleTimeout`;
- limite explícito para corpos de requisição;
- captura de `SIGINT` e `SIGTERM`;
- chamada coordenada a `Server.Shutdown`;
- janela limitada para concluir requisições em andamento.

### Health check e readiness

Faltam endpoints separados de liveness e readiness, com validação do
PostgreSQL no readiness e timeout curto.

## P1 — Produto inicial

### Operações de listas

O CRUD de listas está completo:

- criar, listar e consultar;
- atualizar parcialmente com `PATCH`;
- remover com `DELETE`;
- restringir atualização e remoção ao owner.

### Completar operações de itens

Já existem criação e atualização. Faltam:

- listar itens de uma lista;
- consultar um item;
- remover um item;
- definir paginação ou limite para coleções extensas;
- decidir se a atualização de item continuará exigindo todos os campos.

### Gestão de membros e compartilhamento

Os papéis `owner`, `editor` e `viewer` existem, mas não há endpoints para:

- listar membros;
- adicionar membro ou criar convite;
- alterar papel;
- remover membro;
- transferir propriedade;
- sair voluntariamente de uma lista.

Antes da implementação, deve ser decidido se o compartilhamento será direto
com um usuário existente ou baseado em convite.

### OpenAPI

O OpenAPI documenta cadastro, autenticação e listas. Ainda faltam os contratos
dos endpoints de itens e uma validação automática da especificação no CI.

### Múltiplas origens CORS

`ALLOWED_ORIGIN` aceita somente uma origem. Falta aceitar uma lista explícita,
validá-la no bootstrap e cobrir origens permitidas, recusadas e preflight em
testes.

## P2 — Evolução técnica

### Operações de conta

Somente o cadastro está disponível. Devem ser definidos os casos de uso para:

- consultar e atualizar o próprio perfil;
- alterar ou recuperar senha;
- excluir a conta;
- revogar tokens após alterações sensíveis;
- tratar listas pertencentes a uma conta removida.

### Observabilidade e CI

Faltam logging estruturado, níveis por ambiente, métricas HTTP e do banco,
validação do OpenAPI e pipeline com formatação, vet, testes e race detector.

### Autenticação das aplicações clientes

O `client_id` identifica o cliente, mas não comprova sua identidade. Antes de
introduzir `app_token`, é necessário identificar os tipos reais de cliente e
avaliar as limitações de segredos embarcados em aplicações web e móveis.

### Limpeza de schema e código legado

Concluída:

- a migration `000007_drop_sessions` remove a tabela substituída por
  `refresh_tokens`;
- `000008_require_user_password_hash` torna a credencial obrigatória e bloqueia
  login de usuários legados sem senha;
- handlers demonstrativos antigos foram removidos;
- `CreateUseDTO` foi corrigido para `CreateUserDTO`.

## P3 — Produto posterior

### Anexos de itens

Faltam modelo de metadados, armazenamento, autorização, limites, validação de
conteúdo e limpeza de arquivos órfãos.

### Eventos e Server-Sent Events

Faltam definição de eventos, publicação após confirmação transacional,
conexões autenticadas, heartbeat, reconexão, backpressure e eventual retomada
por `Last-Event-ID`.
