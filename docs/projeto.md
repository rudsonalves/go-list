# Projeto GoList

A **GoList** é uma aplicação para gerenciamento de listas de compras
compartilhadas. Ela permite que usuários criem listas, adicionem itens e
colaborem com outras pessoas por meio de uma API HTTP.

O projeto nasceu em paralelo ao texto *Go - Essencial Volume 2* e serviu como
contexto contínuo para apresentar a construção de APIs HTTP em Go. Essa origem,
porém, não limita sua finalidade: a GoList possui ciclo de vida, decisões
técnicas e roadmap próprios e deve evoluir para um produto independente.

Essa escolha de domínio é intencional. Uma lista de compras é simples de entender, mas contém problemas comuns em aplicações reais: cadastro de usuários, validação de dados, rotas, respostas JSON, autenticação, permissões, persistência, upload de arquivos, eventos em tempo real, testes, logs, métricas e deploy.

## Escopo do Projeto

A GoList tem sido construída de forma incremental. Inicialmente, a aplicação
teve apenas handlers simples, dados em memória e respostas JSON básicas. Com
sua evolução, ganhou novas responsabilidades e passou a seguir uma arquitetura
monolítica modular.

Essa arquitetura orienta o desenvolvimento do produto. Suas decisões devem
responder às necessidades da aplicação e não à ordem de apresentação de
conteúdo externo.

A API reúne progressivamente os seguintes recursos, alguns já implementados e
outros previstos no roadmap do produto:

* cadastro e autenticação de usuários;
* criação, consulta, atualização e remoção de listas de compras;
* inclusão, alteração e remoção de itens;
* compartilhamento de listas entre usuários;
* permissões por lista;
* upload de imagens para itens;
* notificações em tempo real usando Server-Sent Events;
* persistência em PostgreSQL;
* migrations;
* testes automatizados;
* logging estruturado;
* métricas e health checks;
* preparação para execução em produção.

Nem todas essas funcionalidades estão disponíveis. A aplicação começou pequena
e continua evoluindo de forma incremental, com prioridade para consistência do
domínio, segurança e qualidade operacional.

## Ciclo de Vida do Projeto

A GoList atravessa duas fases distintas:

1. **Formação da base:** desenvolvimento em paralelo ao livro, com incrementos
   orientados pelos assuntos estudados e consolidação da arquitetura atual.
2. **Evolução independente:** desenvolvimento orientado pelo roadmap do
   produto, no qual o livro apenas referencia decisões, exemplos e trechos de
   código relevantes.

O projeto encontra-se temporariamente congelado entre essas fases. Durante
esse intervalo, a arquitetura aplicada até o momento será revisada no contexto
do livro. O congelamento não representa abandono nem conclusão do produto:
serve para estabilizar a base, registrar decisões e evitar que mudanças
simultâneas prejudiquem a revisão.

Encerrada essa etapa, a GoList retoma seu desenvolvimento como projeto
autônomo. A evolução do código não precisa acompanhar capítulos, edições ou o
cronograma do livro.

## Relação com o Livro

O livro registra parte da origem e da evolução técnica da GoList, mas não é a
fonte de verdade do produto. Durante a fase de formação da base, projeto e
texto evoluíram próximos. Na fase independente, o livro passa a consumir
referências e trechos selecionados do projeto, sem determinar sua arquitetura
ou seu roadmap.

Este documento descreve a direção funcional e arquitetural do produto. Ele não
declara que todo o escopo já está disponível no código.

Para evitar ambiguidade, a documentação é dividida assim:

* este arquivo apresenta a visão, o ciclo de vida e o produto-alvo;
* `docs/api.md` registra somente o contrato HTTP implementado;
* `docs/swagger/openapi.yaml` fornece a especificação executável disponível;
* `docs/pendencias.md` registra lacunas, prioridades e critérios de conclusão;
* o código e seus testes são a fonte de verdade do comportamento executável.

### Estado funcional atual

Estão implementados:

* cadastro, login, renovação de access token e logout;
* access token JWT e refresh token opaco persistido;
* criação, listagem, consulta, atualização e remoção de listas;
* criação e atualização de itens;
* autorização interna pelos papéis `owner`, `editor` e `viewer`;
* persistência PostgreSQL, migrations e testes automatizados;
* request ID, CORS, logging básico e recuperação de panic.

Ainda não estão completos:

* operações de usuários e itens;
* endpoints de membros e compartilhamento;
* upload de imagens, eventos e SSE;
* logging estruturado, métricas e health checks;
* endurecimento de segurança e operação para produção.

O detalhamento e a ordem sugerida estão em `docs/pendencias.md`.

## Entidades Iniciais

O domínio inicial da GoList é composto por quatro entidades principais.

![Entidades da GoList](images/entidades.png "height=30%")

```text
User
 └── participa de uma ou mais listas por Membership

ShoppingList
 ├── relaciona usuários por Membership
 └── possui vários itens

ShoppingItem
 └── representa um item da lista

Membership
 └── define o vínculo e o papel do usuário na lista
 ```

A imagem acima resume a relação inicial entre essas entidades: usuários participam de listas por um relacionamento explícito, e listas possuem itens.

Um **User** representa uma pessoa que utiliza a aplicação. Ele possui identificador, nome, email e credenciais de acesso, além de estar associado aos tokens usados na autenticação.

Uma **ShoppingList** representa uma lista de compras. Ela possui um nome e um conjunto de itens. O vínculo de dono e demais participantes é modelado pela entidade **Membership**, usando papéis como `owner`, `editor` e `viewer`.

Um **ShoppingItem** representa um item dentro de uma lista. Ele possui descrição, quantidade e um estado indicando se já foi comprado. Imagens e outros metadados permanecem como extensões futuras.

Uma **Membership** representa o relacionamento entre usuário e lista. Desde o início, essa entidade permite manter o owner da lista como regra de domínio e prepara a base para compartilhamento sem refatoração estrutural.

## Evolução do Domínio

O domínio já incorpora usuários, listas, itens e memberships. Anexos e eventos
serão acrescentados quando forem priorizados no roadmap.

```text
User
 ├── cria listas
 └── participa de listas compartilhadas

ShoppingList
 ├── possui itens
 ├── possui membros
 └── gera eventos

ShoppingItem
 ├── pode ser marcado como comprado
 └── pode possuir anexos

Event
 └── representa alterações relevantes na aplicação
```

As entidades adicionais são introduzidas apenas quando se tornam necessárias.
Essa evolução evita que a arquitetura fique maior do que o problema que o
produto precisa resolver.

## Regras de Domínio Iniciais

As primeiras regras da GoList são simples:

* um usuário deve possuir nome e email;
* uma lista deve possuir nome;
* uma lista deve possuir ao menos um vínculo em Membership;
* uma lista deve ter exatamente um vínculo com papel `owner`;
* um item deve pertencer a uma lista;
* um item deve possuir descrição;
* a quantidade de um item deve ser maior que zero;
* um item pode estar pendente ou comprado.

Essas regras orientam a validação, a organização dos handlers e os casos de
uso. Ao longo da evolução do projeto, cada uma é mantida na camada de domínio,
aplicação ou persistência correspondente à sua natureza.


## Recursos HTTP Iniciais

A API é organizada em torno de recursos HTTP. O contrato inicial foi definido
com rotas para usuários, listas e itens:

```text
Usuários
────────
POST   /users
GET    /users
GET    /users/{id}
PUT    /users/{id}
DELETE /users/{id}

Listas
──────
POST   /lists
GET    /lists
GET    /lists/{id}
PUT    /lists/{id}
DELETE /lists/{id}

Itens
─────
POST   /lists/{id}/items
GET    /items/{id}
PATCH  /items/{id}
DELETE /items/{id}
```

Essas rotas representam o contrato inicial pretendido, mas ainda não estão
todas implementadas. Autenticação, criação e consulta de listas e parte das
operações de itens já estão disponíveis. O contrato HTTP efetivamente
registrado é mantido em `docs/api.md`; as operações ausentes e os recursos de
membros, anexos, tempo real e observabilidade estão em `docs/pendencias.md`.

## Formato das Respostas

A GoList adota respostas JSON padronizadas. Respostas bem-sucedidas utilizam o campo `data`.

```json
{
    "data": {
        "id": "list_123",
        "name": "Compras da semana"
    }
}
```

Quando a resposta precisa incluir informações complementares, como paginação, o campo `meta` pode ser usado.

```json
{
    "data": [
        {
            "id": "list_123",
            "name": "Compras da semana"
        }
    ],
    "meta": {
        "page": 1,
        "limit": 10
    }
}
```

Erros são retornados com o campo `error`.

```json
{
    "error": {
        "code": "VALIDATION_ERROR",
        "message": "Nome da lista é obrigatório."
    }
}
```

Esse formato pode ser refinado com a evolução do contrato, mas a ideia central
permanece a mesma: clientes da API devem receber respostas previsíveis e
consistentes.

## Organização Inicial

Na fase inicial, a GoList utilizou uma estrutura pequena. O foco esteve em HTTP,
handlers, rotas, leitura de requisições e escrita de respostas.

A primeira organização possível era:

```text
golist/
├── go.mod
└── main.go
```

Com o aumento das rotas, a aplicação passou a separar responsabilidades em arquivos diferentes.

```text
golist/
├── go.mod
├── main.go
├── routes.go
├── users.go
├── lists.go
└── items.go
```

Essa separação intermediária manteve o código legível durante a formação da
base. A organização atual, descrita adiante, evoluiu para módulos internos.

## Arquitetura do Projeto

A GoList é desenvolvida como um **monólito modular**. Isso significa que a aplicação é entregue como um único serviço, mas seu código é organizado em módulos internos relacionados às áreas do domínio.

Os módulos principais são definidos a partir das responsabilidades da
aplicação. Na documentação, eles são apresentados em português. Na estrutura
de diretórios, são usados nomes em inglês, uma prática comum em projetos Go e
em bases de código mantidas por equipes técnicas.

| Módulo       | Diretório     | Responsabilidade                                                                |
| ------------ | ------------- | ------------------------------------------------------------------------------- |
| Autenticação | `auth`        | Login, validação de credenciais, sessões, tokens e identidade autenticada.      |
| Usuários     | `users`       | Cadastro, dados de perfil e operações relacionadas à conta do usuário.          |
| Listas       | `lists`       | Criação, consulta, atualização e remoção de listas de compras.                  |
| Itens        | `items`       | Inclusão, alteração, remoção e marcação de itens de uma lista.                  |
| Anexos       | `attachments` | Upload, armazenamento e consulta de imagens de itens.                           |
| Eventos      | `events`      | Registro e publicação de eventos internos da aplicação.                         |
| Tempo real   | `realtime`    | Conexões Server-Sent Events e distribuição de eventos para clientes conectados. |

Memberships e papéis pertencem ao domínio de `lists`. Convites e outros fluxos de compartilhamento podem justificar um módulo próprio caso adquiram comportamento suficiente durante a evolução do projeto.

Os módulos `auth`, `users`, `lists` e `items` já existem. `attachments`,
`events` e `realtime` serão criados somente quando os recursos correspondentes
forem priorizados.

Cada módulo possui, conforme sua necessidade, as seguintes camadas internas:

```text
transport ──▶ application ──▶ domain ◀── infrastructure
```

Essa direção é importante. A camada de `transport` recebe chamadas externas e aciona a camada de `application`. A camada de `application` coordena regras e operações do `domain`. A camada de `infrastructure` implementa detalhes técnicos necessários para que a aplicação funcione, como banco de dados, armazenamento de arquivos ou publicação de eventos.

O `domain` deve ser a parte mais estável do módulo. Ele representa entidades, regras e contratos importantes para o negócio. Ele não deve depender de HTTP, banco de dados, JSON ou bibliotecas de infraestrutura.

## Responsabilidades das Camadas

A camada **transport** contém os adaptadores de entrada da aplicação. Atualmente,
ela é formada principalmente por handlers HTTP, leitura de parâmetros,
decodificação de JSON, validação de formato e escrita de respostas. O nome
também permite acomodar outros mecanismos de entrada no futuro, como comandos
CLI, consumidores de filas ou endpoints gRPC.

A camada **application** contém os casos de uso. Ela coordena operações como criar usuário, criar lista, adicionar item, compartilhar lista ou marcar item como comprado. Essa camada organiza o fluxo da operação e chama o domínio e as interfaces necessárias.

A camada **domain** contém as entidades, regras de negócio, erros de domínio e contratos que expressam o comportamento central do módulo. Regras como "um item deve possuir descrição" ou "apenas membros podem alterar uma lista" pertencem a essa camada quando deixam de ser apenas validações de entrada.

A camada **infrastructure** contém implementações técnicas. Repositórios SQL, armazenamento local de arquivos, geração de tokens, logs, métricas e integração com serviços externos ficam nessa camada.

A relação entre as camadas pode ser representada assim:

```text
Cliente HTTP
     │
     ▼
transport
     │
     ▼
application
     │
     ▼
domain
     ▲
     │
infrastructure
```

Na prática, a infraestrutura fornece implementações usadas pela aplicação, mas o domínio continua protegido de detalhes externos. Esse desenho permite estudar HTTP, persistência e integração sem espalhar detalhes técnicos por todo o código.

## Organização Atual

A estrutura atual acomoda configuração, autenticação, persistência e testes,
mantendo os módulos de negócio dentro de `internal/`:

```text
golist/
├── cmd/
│   ├── main.go
│   ├── server.go
│   └── register_routes.go
│
├── internal/
│   ├── auth/
│   │   ├── transport/
│   │   ├── application/
│   │   ├── domain/
│   │   └── infrastructure/
│   │
│   ├── users/
│   │   ├── transport/
│   │   ├── application/
│   │   ├── domain/
│   │   └── infrastructure/
│   │
│   ├── lists/
│   │   ├── transport/
│   │   ├── application/
│   │   ├── domain/
│   │   └── infrastructure/
│   │
│   ├── items/
│   │   ├── transport/
│   │   ├── application/
│   │   ├── domain/
│   │   └── infrastructure/
│   │
│   ├── bootstrap/
│   └── shared/
│
├── migrations/
├── docs/
├── docker-compose.yml
├── go.mod
└── go.sum
```

`bootstrap` concentra configuração e inicialização. `shared` reúne componentes
HTTP e middlewares que não pertencem a um módulo de negócio específico. Cada
módulo possui autonomia interna, mas todos fazem parte do mesmo processo e do
mesmo deploy.

Novos diretórios não são criados antecipadamente. Módulos como `attachments`,
`events` e `realtime` surgirão apenas quando houver uma razão concreta para sua
existência.

## Persistência

Nos exemplos iniciais, a GoList utilizou dados em memória. Isso simplificou a
apresentação e permitiu concentrar a atenção no funcionamento da API HTTP.

A aplicação atualmente utiliza **PostgreSQL** como banco de dados relacional,
acessado a partir de Go por meio do pacote `database/sql`. Drivers, migrations,
transações e implementações de repositórios ficam na camada de
`infrastructure`.

Essa separação permite:

* representar dados em estruturas Go;
* receber e validar dados enviados por clientes;
* persistir dados de forma durável;
* isolar o acesso ao banco dentro da infraestrutura de cada módulo.

## Decisões de Base

Algumas decisões ajudam a manter a evolução da GoList coerente:

* **Banco de dados:** PostgreSQL é o banco relacional usado pela aplicação.
* **Acesso ao banco:** o projeto usa `database/sql` como base e introduz bibliotecas auxiliares apenas quando elas trazem benefício claro.
* **Migrations:** alterações no schema do banco são versionadas em arquivos próprios dentro de `migrations/`.
* **Regra de schema:** criação e atualização do banco de dados são feitas exclusivamente por migrations.
* **Configuração:** valores como porta HTTP, string de conexão e parâmetros de ambiente são lidos da configuração, não fixados diretamente no código.
* **Identificadores:** as entidades usam UUIDs como identificadores estáveis.
* **Erros:** erros de domínio, validação e infraestrutura são tratados de forma separada e convertidos em respostas HTTP consistentes na camada de `transport`.
* **Testes:** o projeto reúne testes de handlers, casos de uso, infraestrutura e integração com PostgreSQL.
* **Tempo real:** atualizações para clientes conectados serão feitas com Server-Sent Events, a partir de eventos internos da aplicação.

## Autenticação e Permissões

A GoList distingue usuários autenticados de usuários anônimos por meio de
access tokens JWT. Login, renovação e logout já fazem parte da aplicação.

As operações implementadas sobre listas e itens respeitam permissões. Por exemplo:

* apenas usuários autenticados podem criar listas;
* apenas membros de uma lista podem visualizar seus itens;
* apenas usuários com permissão adequada poderão convidar outros membros quando esse fluxo for implementado;
* apenas participantes autorizados podem alterar ou remover itens.

Essas regras aproximam a aplicação de cenários reais sem tornar o domínio excessivamente complexo.

## Eventos, SSE e Observabilidade

O roadmap da GoList inclui recursos mais avançados que ainda não estão
implementados.

Eventos internos permitirão representar ações importantes, como criação de listas, inclusão de itens ou marcação de itens como comprados.

Server-Sent Events permitirão que clientes acompanhem alterações em tempo real. Esse recurso combina bem com a GoList porque listas compartilhadas precisam refletir mudanças feitas por outros participantes enquanto a aplicação está aberta.

Logging estruturado, métricas, health checks e readiness checks ajudarão a preparar a aplicação para execução em produção.

## Princípios do Projeto

A GoList segue estes princípios:

* usar prioritariamente a biblioteca padrão da linguagem;
* introduzir dependências externas apenas quando elas forem realmente úteis;
* evoluir a arquitetura de forma incremental;
* evitar abstrações prematuras;
* organizar o monólito em módulos com responsabilidades claras;
* separar `transport`, `application`, `domain` e `infrastructure` dentro dos módulos quando essa separação trouxer clareza;
* retornar respostas HTTP consistentes;
* escrever código Go simples, idiomático e testável;
* desenvolver um produto real sem perder a clareza que marcou sua origem.

Esses princípios orientam as decisões do projeto. A GoList evolui de uma base
simples para uma aplicação organizada, testável, persistente, observável e
pronta para ser executada em ambiente de produção.

## Colaboração com IA

Para usar IA como apoio de implementação sem perder consistência técnica, o projeto segue um fluxo de trabalho explícito.

Antes de implementar uma tarefa com IA:

* definir claramente o recurso HTTP a ser alterado ou criado;
* descrever as regras de domínio envolvidas;
* identificar a camada correta da mudança (`transport`, `application`, `domain` ou `infrastructure`).

Durante a implementação:

* manter mudanças pequenas e orientadas a uma responsabilidade por vez;
* preservar o contrato de respostas JSON (`data`, `meta`, `error`);
* tratar erros de domínio, validação e infraestrutura de forma distinta;
* evitar abstrações prematuras e bibliotecas externas sem necessidade comprovada.

Ao finalizar a tarefa:

* validar se a mudança respeita os princípios do projeto;
* atualizar documentação pública quando houver alteração de comportamento;
* incluir ou ajustar testes relacionados à funcionalidade alterada;
* registrar limitações e próximos passos quando a entrega for incremental.

Como referência operacional para agentes, este repositório mantém um guia dedicado em `AGENTS.md`, alinhado a este documento e ao `README.md`.
