# Proposta de Entidades - GoList

Este documento consolida uma proposta inicial de modelagem de entidades da GoList, extraída de [projeto.md](projeto.md), para orientar as próximas implementações.

## Objetivo

- registrar as entidades principais do domínio;
- explicitar atributos e regras de validação iniciais;
- antecipar entidades de evolução (compartilhamento, anexos, eventos e autenticação);
- servir de base para contratos de API, casos de uso e migrations.

## Escopo Inicial (MVP)

As entidades iniciais são:

1. User
2. ShoppingList
3. ShoppingItem

### 1) User

Representa uma pessoa usuária da aplicação.

Atributos sugeridos:

- id: identificador estável
- name: nome
- email: email
- created_at
- updated_at

Regras iniciais:

- deve possuir name;
- deve possuir email.

Observações:

- autenticação (senha, sessão, token) entra em etapa posterior;
- email deve ser tratado como único quando houver persistência relacional.

### 2) ShoppingList

Representa uma lista de compras.

Atributos sugeridos:

- id: identificador estável
- owner_id: referência para User
- name: nome da lista
- created_at
- updated_at

Regras iniciais:

- deve possuir name;
- deve pertencer a um usuário (owner_id).

Observações:

- em etapas futuras, terá membros e permissões associadas.

### 3) ShoppingItem

Representa um item dentro de uma lista.

Atributos sugeridos:

- id: identificador estável
- list_id: referência para ShoppingList
- description: descrição do item
- quantity: quantidade
- status: estado do item
- created_at
- updated_at

Regras iniciais:

- deve pertencer a uma lista (list_id);
- deve possuir description;
- quantity deve ser maior que zero;
- status deve ser pendente ou comprado.

Enum sugerido para status:

- pending
- purchased

## Relacionamentos

- User (1) -> (N) ShoppingList
- ShoppingList (1) -> (N) ShoppingItem
- User (N) <-> (N) ShoppingList (futuro: membros/compartilhamento)

Diagrama conceitual:

```text
User
 ├── cria/possui listas (owner)
 └── participa de listas compartilhadas (futuro)

ShoppingList
 ├── pertence a um owner (User)
 ├── possui itens (ShoppingItem)
 └── possui membros/permissões (futuro)

ShoppingItem
 ├── pertence a uma ShoppingList
 ├── pode ser marcado como comprado
 └── pode possuir anexos (futuro)
```

## Entidades de Evolução (Fase Posterior)

Com base na evolução prevista no projeto, as próximas entidades candidatas são:

### Membership (Sharing)

Relaciona usuários a listas compartilhadas e permite controlar papéis/permissões.

Atributos sugeridos:

- id
- list_id
- user_id
- role (ex.: owner, editor, viewer)
- created_at

Regras sugeridas:

- user e list devem existir;
- um par (list_id, user_id) deve ser único;
- permissões derivam do role.

### ItemAttachment (Attachments)

Representa anexos (imagens) ligados a itens.

Atributos sugeridos:

- id
- item_id
- storage_key
- content_type
- size_bytes
- created_at

Regras sugeridas:

- item deve existir;
- restringir tipos de conteúdo permitidos;
- validar tamanho máximo.

### DomainEvent (Events)

Representa eventos relevantes para auditoria, integração e realtime (SSE).

Atributos sugeridos:

- id
- aggregate_type (ex.: shopping_list, shopping_item)
- aggregate_id
- event_type
- payload_json
- occurred_at

Regras sugeridas:

- event_type deve ser conhecido pela aplicação;
- payload deve respeitar schema mínimo por tipo de evento.

### AuthSession / AuthToken / AuthRefreshToken (Auth)

Entidades de autenticação para suportar identificação de usuário, renovação de sessão e revogação segura de credenciais.

Atributos sugeridos (sessão):

- id
- user_id
- token_hash (access token hash, quando persistido)
- expires_at
- revoked_at
- created_at

Atributos sugeridos (refresh token):

- id
- session_id
- token_hash
- expires_at
- revoked_at
- rotated_from_id
- created_at

Regras sugeridas:

- sessão vinculada a user existente;
- token armazenado com hash;
- sessão expirada/revogada não pode autenticar requisições;
- refresh token deve pertencer a uma sessão existente;
- refresh token deve suportar rotação (cadeia via rotated_from_id);
- refresh token revogado, expirado ou reutilizado deve ser bloqueado.

## Regras de Integridade (base para migrations)

Quando o schema for criado em PostgreSQL, aplicar por migrations:

- chaves primárias em todas as entidades;
- chaves estrangeiras para owner_id, list_id, item_id, user_id e session_id conforme relação;
- constraints de não nulo para campos obrigatórios;
- constraint de quantity > 0 em ShoppingItem;
- constraint de status em ShoppingItem (pending|purchased);
- índice único para email de User;
- índices em colunas de relacionamento (owner_id, list_id, user_id, item_id, session_id);
- índice único para token_hash de refresh token;
- auto-relacionamento opcional para rotação de refresh token (rotated_from_id -> auth_refresh_tokens.id).

## Decisões em Aberto

Itens a definir antes da modelagem física final:

1. formato de identificadores (UUID, bigint ou outro);
2. estratégia de soft delete (se houver);
3. padronização de timezone para timestamps (recomendado UTC);
4. nomenclatura final de tabelas e colunas no PostgreSQL;
5. granularidade de permissões no compartilhamento.

## Próximo Passo Recomendado

Produzir um documento de mapeamento entidade -> tabela SQL com DDL inicial e plano de versionamento de migrations para:

1. baseline de users, shopping_lists e shopping_items;
2. índices e constraints mínimos;
3. roadmap de migrations para sharing, attachments e events.
