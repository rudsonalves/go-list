# Proposta de Entidades - GoList

Este documento consolida uma proposta inicial de modelagem de entidades da GoList, extraída de [Projeto.md](Projeto.md), para orientar as próximas implementações.

## Objetivo

- registrar as entidades principais do domínio;
- explicitar atributos e regras de validação iniciais;
- antecipar entidades de evolução (compartilhamento, anexos, eventos e autenticação), em linha com os módulos previstos no projeto;
- servir de base para contratos de API, casos de uso e migrations.

## Escopo Inicial (MVP)

As entidades iniciais são:

1. User
2. ShoppingList
3. ShoppingItem
4. Membership

### 1) User

Representa uma pessoa usuária da aplicação.

Atributos sugeridos:

- id: identificador estável (UUID)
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

- id: identificador estável (UUID)
- name: nome da lista
- created_at
- updated_at

Regras iniciais:

- deve possuir name;
- deve possuir ao menos um vínculo com usuário em Membership;
- deve ter exatamente um vínculo com papel owner.

Observações:

- compartilhamento e permissões evoluem sobre a mesma estrutura de Membership.

### 3) ShoppingItem

Representa um item dentro de uma lista.

Atributos sugeridos:

- id: identificador estável (UUID)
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

### 4) Membership

Representa o relacionamento entre usuário e lista.

Atributos sugeridos:

- id: identificador estável (UUID)
- list_id: referência para ShoppingList
- user_id: referência para User
- role: papel do usuário na lista
- created_at

Regras iniciais:

- user e list devem existir;
- um par (list_id, user_id) deve ser único;
- role deve aceitar owner, editor ou viewer;
- cada lista deve ter exatamente um owner.

## Relacionamentos

- User (N) <-> (N) ShoppingList (via Membership)
- ShoppingList (1) -> (N) ShoppingItem

Observação:

- o owner é representado como Membership com role = owner;
- compartilhamento é evolução de regras/permissões, sem mudança estrutural do relacionamento base.

Diagrama conceitual:

```text
User
 └── participa de listas via Membership

ShoppingList
 ├── relaciona usuários via Membership
 ├── possui itens (ShoppingItem)
 └── define permissões por role (owner/editor/viewer)

ShoppingItem
 ├── pertence a uma ShoppingList
 ├── pode ser marcado como comprado
 └── pode possuir anexos (futuro)

Membership
 ├── liga User a ShoppingList
 └── define papel do participante na lista
```

## Entidades de Evolução e Aprofundamento

Com base na evolução prevista no projeto, os próximos incrementos incluem entidades futuras e aprofundamento de entidades já presentes:

### Membership (Lists, baseline)

Relaciona usuários a listas compartilhadas e permite controlar papéis/permissões.

Status no projeto:

- entidade de baseline do domínio de listas, desde o início;
- convites e regras de compartilhamento poderão permanecer em `lists` ou justificar outro módulo se adquirirem comportamento próprio.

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

### Event (Events)

Representa eventos relevantes para auditoria, integração e distribuição em tempo real (SSE).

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

Observação:

- o módulo `realtime` é uma capacidade de entrega de eventos (SSE), não uma entidade própria de domínio.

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

- identificadores primários no formato UUID em todas as entidades;
- chaves primárias em todas as entidades;
- chaves estrangeiras para list_id, item_id, user_id e session_id conforme relação;
- constraints de não nulo para campos obrigatórios;
- constraint de quantity > 0 em ShoppingItem;
- constraint de status em ShoppingItem (pending|purchased);
- constraint de role em Membership (owner|editor|viewer);
- índice único para (list_id, user_id) em Membership;
- constraint para garantir owner único por lista (ex.: índice único parcial para role = owner);
- índice único para email de User;
- índices em colunas de relacionamento (list_id, user_id, item_id, session_id);
- índice único para token_hash de refresh token;
- auto-relacionamento opcional para rotação de refresh token (rotated_from_id -> auth_refresh_tokens.id).

## Decisões em Aberto

Itens a definir antes da modelagem física final:

1. estratégia de soft delete (se houver);
2. padronização de timezone para timestamps (recomendado UTC);
3. nomenclatura final de tabelas e colunas no PostgreSQL;
4. granularidade de permissões no compartilhamento.

Decisão registrada:

- formato de identificadores definido como UUID.

## Mapeamento para Módulos do Projeto

Relação entre entidades e módulos descritos em [Projeto.md](Projeto.md):

- User -> users;
- ShoppingList -> lists;
- ShoppingItem -> items;
- Membership -> lists (baseline do relacionamento user x lista);
- ItemAttachment -> attachments;
- Event -> events;
- AuthSession/AuthRefreshToken -> auth;
- realtime -> consumo/distribuição de Event via SSE (sem nova entidade base).

Não há um módulo `sharing` definido antecipadamente. Esse limite só será criado se os fluxos de compartilhamento exigirem responsabilidade própria durante a evolução da aplicação.

## Próximo Passo Recomendado

Produzir um documento de mapeamento entidade -> tabela SQL com DDL inicial e plano de versionamento de migrations para:

1. baseline de users, shopping_lists, shopping_items e memberships;
2. índices e constraints mínimos;
3. roadmap de migrations para attachments e events, além de eventuais evoluções das regras de compartilhamento em `lists`.
