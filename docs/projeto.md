# Projeto GoList

A **GoList** é a aplicação-base utilizada ao longo deste volume. Ela representa uma API HTTP para gerenciamento de listas de compras compartilhadas, permitindo que usuários criem listas, adicionem itens e colaborem com outras pessoas.

O objetivo da GoList não é apresentar um produto completo desde o início. Seu papel é servir como um contexto contínuo para estudar a construção de APIs HTTP em Go. Cada capítulo adiciona uma parte do projeto conforme novos conceitos são apresentados.

Essa escolha de domínio é intencional. Uma lista de compras é simples de entender, mas contém problemas comuns em aplicações reais: cadastro de usuários, validação de dados, rotas, respostas JSON, autenticação, permissões, persistência, upload de arquivos, eventos em tempo real, testes, logs, métricas e deploy.

## Escopo do Projeto

A GoList será construída de forma incremental. Nos primeiros capítulos, a aplicação terá apenas handlers simples, dados em memória e respostas JSON básicas. Com o avanço do livro, ela ganhará novas responsabilidades e passará a seguir uma arquitetura monolítica modular.

Essa arquitetura não será o foco principal do volume. O foco continuará sendo o desenvolvimento de APIs HTTP em Go. Ainda assim, ela servirá como direção para organizar o projeto conforme os exemplos deixarem de ser isolados e passarem a compor uma aplicação maior.

Ao final do volume, a API deverá reunir recursos como:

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

Nem todas essas funcionalidades existirão ao mesmo tempo desde o começo. A aplicação começa pequena para que cada conceito seja compreendido antes de ser combinado com os demais.

## Entidades Iniciais

No início, o domínio da GoList é composto por quatro entidades principais.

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

Um **User** representa uma pessoa que utiliza a aplicação. Inicialmente, ele possui informações simples, como identificador, nome e email. Mais adiante, será associado a autenticação, sessões ou tokens.

Uma **ShoppingList** representa uma lista de compras. Ela possui um nome e um conjunto de itens. O vínculo de dono e demais participantes é modelado pela entidade **Membership**, usando papéis como `owner`, `editor` e `viewer`.

Um **ShoppingItem** representa um item dentro de uma lista. Ele possui descrição, quantidade e um estado indicando se já foi comprado. Em capítulos posteriores, poderá receber imagens e outros metadados.

Uma **Membership** representa o relacionamento entre usuário e lista. Desde o início, essa entidade permite manter o owner da lista como regra de domínio e prepara a base para compartilhamento sem refatoração estrutural.

## Evolução do Domínio

Com o avanço do projeto, novas entidades serão incorporadas.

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

Essas entidades adicionais serão apresentadas apenas quando forem necessárias. Essa evolução evita que a arquitetura inicial fique maior do que o problema estudado em cada capítulo.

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

Essas regras serão usadas nos capítulos sobre JSON, validação, organização de handlers e casos de uso. No começo, algumas delas podem aparecer diretamente nos handlers. Depois, serão movidas para camadas mais adequadas conforme a aplicação crescer.


## Recursos HTTP Iniciais

A API será organizada em torno de recursos HTTP. A primeira versão da GoList terá rotas para usuários, listas e itens.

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

Essas rotas formam o contrato inicial da aplicação. Novos recursos serão adicionados posteriormente para autenticação, membros, anexos, eventos em tempo real e observabilidade.

## Formato das Respostas

A GoList adotará respostas JSON padronizadas. Respostas bem-sucedidas utilizarão o campo `data`.

```json
{
    "data": {
        "id": "list_123",
        "name": "Compras da semana"
    }
}
```

Quando a resposta precisar incluir informações complementares, como paginação, o campo `meta` poderá ser usado.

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

Erros serão retornados com o campo `error`.

```json
{
    "error": {
        "code": "VALIDATION_ERROR",
        "message": "Nome da lista é obrigatório."
    }
}
```

Esse formato será refinado ao longo do livro, mas a ideia central permanece a mesma: clientes da API devem receber respostas previsíveis e consistentes.

## Organização Inicial

Nos primeiros capítulos, a GoList utilizará uma estrutura pequena. O foco inicial estará em HTTP, handlers, rotas, leitura de requisições e escrita de respostas.

Uma organização inicial possível é:

```text
golist/
├── go.mod
└── main.go
```

Conforme as rotas aumentarem, a aplicação poderá separar responsabilidades em arquivos diferentes.

```text
golist/
├── go.mod
├── main.go
├── routes.go
├── users.go
├── lists.go
└── items.go
```

Essa separação ainda é simples. Ela existe apenas para manter o código legível enquanto os conceitos fundamentais são estudados.

## Arquitetura do Projeto

A GoList será desenvolvida como um **monólito modular**. Isso significa que a aplicação será entregue como um único serviço, mas seu código será organizado em módulos internos relacionados às áreas do domínio.

Os módulos principais serão definidos a partir das responsabilidades da aplicação. No texto, eles serão apresentados em português. Na estrutura de diretórios, usaremos nomes em inglês, uma prática comum em projetos Go e em bases de código mantidas por equipes técnicas.

| Módulo           | Diretório     | Responsabilidade                                                                |
| ---------------- | ------------- | ------------------------------------------------------------------------------- |
| Autenticação     | `auth`        | Login, validação de credenciais, sessões, tokens e identidade autenticada.      |
| Usuários         | `users`       | Cadastro, dados de perfil e operações relacionadas à conta do usuário.          |
| Listas           | `lists`       | Criação, consulta, atualização e remoção de listas de compras.                  |
| Itens            | `items`       | Inclusão, alteração, remoção e marcação de itens de uma lista.                  |
| Anexos           | `attachments` | Upload, armazenamento e consulta de imagens de itens.                           |
| Eventos          | `events`      | Registro e publicação de eventos internos da aplicação.                         |
| Tempo real       | `realtime`    | Conexões Server-Sent Events e distribuição de eventos para clientes conectados. |

Memberships e papéis pertencem inicialmente ao domínio de `lists`. Convites e outros fluxos de compartilhamento poderão justificar um módulo próprio apenas se adquirirem comportamento suficiente durante a evolução do projeto.

Nem todos os módulos existirão desde o início. Os primeiros capítulos trabalharão principalmente com usuários, listas e itens. Os demais aparecerão conforme os recursos correspondentes forem estudados.

Cada módulo poderá possuir suas próprias camadas internas:

```text
transport ──▶ application ──▶ domain ◀── infrastructure
```

Essa direção é importante. A camada de `transport` recebe chamadas externas e aciona a camada de `application`. A camada de `application` coordena regras e operações do `domain`. A camada de `infrastructure` implementa detalhes técnicos necessários para que a aplicação funcione, como banco de dados, armazenamento de arquivos ou publicação de eventos.

O `domain` deve ser a parte mais estável do módulo. Ele representa entidades, regras e contratos importantes para o negócio. Ele não deve depender de HTTP, banco de dados, JSON ou bibliotecas de infraestrutura.

## Responsabilidades das Camadas

A camada **transport** contém os adaptadores de entrada da aplicação. No contexto deste volume, ela será formada principalmente por handlers HTTP, leitura de parâmetros, decodificação de JSON, validação de formato e escrita de respostas. O nome também permite acomodar outros mecanismos de entrada no futuro, como comandos CLI, consumidores de filas ou endpoints gRPC.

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

## Organização Final Esperada

Nos capítulos mais avançados, a estrutura será reorganizada para acomodar configuração, autenticação, persistência, testes, armazenamento de arquivos e integração com serviços externos.

Uma estrutura final esperada é:

```text
golist/
├── cmd/
│   └── main.go
│
├── internal/
│   ├── config/
│   ├── middleware/
│   ├── platform/
│   │   ├── database/
│   │   ├── logger/
│   │   └── server/
│   │
│   └── modules/
│       ├── auth/
│       │   ├── transport/
│       │   ├── application/
│       │   ├── domain/
│       │   └── infrastructure/
│       │
│       ├── users/
│       │   ├── transport/
│       │   ├── application/
│       │   ├── domain/
│       │   └── infrastructure/
│       │
│       ├── lists/
│       │   ├── transport/
│       │   ├── application/
│       │   ├── domain/
│       │   └── infrastructure/
│       │
│       ├── items/
│       │   ├── transport/
│       │   ├── application/
│       │   ├── domain/
│       │   └── infrastructure/
│       │
│       ├── attachments/
│       │   ├── transport/
│       │   ├── application/
│       │   ├── domain/
│       │   └── infrastructure/
│       │
│       ├── events/
│       │   ├── transport/
│       │   ├── application/
│       │   ├── domain/
│       │   └── infrastructure/
│       │
│       └── realtime/
│           ├── transport/
│           ├── application/
│           ├── domain/
│           └── infrastructure/
│
├── migrations/
├── tests/
├── Dockerfile
├── docker-compose.yml
├── go.mod
└── go.sum
```

Essa estrutura não será criada de uma só vez. Ela representa o ponto de chegada. Durante o livro, cada diretório surgirá quando houver uma razão concreta para sua existência.

O diretório `platform` reúne componentes compartilhados que não pertencem a um módulo de negócio específico, como inicialização do servidor HTTP, conexão com banco de dados, configuração e logging.

O diretório `modules` concentra os módulos da aplicação. Cada módulo possui autonomia interna, mas todos continuam fazendo parte do mesmo processo e do mesmo deploy.

## Persistência

No início, a GoList poderá utilizar dados em memória. Isso simplifica os exemplos e permite concentrar a atenção no funcionamento da API HTTP.

Depois, a aplicação passará a utilizar **PostgreSQL** como banco de dados relacional, acessado a partir de Go por meio do pacote `database/sql`. Nesse momento, serão introduzidos drivers, migrations, transações e implementações de repositórios na camada de `infrastructure`.

O objetivo é mostrar a diferença entre:

* representar dados em estruturas Go;
* receber e validar dados enviados por clientes;
* persistir dados de forma durável;
* isolar o acesso ao banco dentro da infraestrutura de cada módulo.

## Decisões de Base

Algumas decisões ajudam a manter a evolução da GoList coerente ao longo do volume:

* **Banco de dados:** PostgreSQL será o banco relacional usado pela aplicação.
* **Acesso ao banco:** o projeto usará `database/sql` como base, introduzindo bibliotecas auxiliares apenas quando elas trouxerem benefício claro.
* **Migrations:** alterações no schema do banco serão versionadas em arquivos próprios dentro de `migrations/`.
* **Regra de schema:** criação e atualização do banco de dados serão feitas exclusivamente por migrations.
* **Configuração:** valores como porta HTTP, string de conexão e parâmetros de ambiente serão lidos por configuração, não fixados diretamente no código.
* **Identificadores:** as entidades terão identificadores estáveis. A escolha concreta entre UUID, inteiros sequenciais ou outro formato será apresentada quando o projeto chegar à persistência.
* **Erros:** erros de domínio, validação e infraestrutura serão tratados de forma separada, mas convertidos em respostas HTTP consistentes na camada de `transport`.
* **Testes:** os capítulos começarão com testes mais simples e evoluirão para testes de handlers, casos de uso e repositórios.
* **Tempo real:** atualizações para clientes conectados serão feitas com Server-Sent Events, a partir de eventos internos da aplicação.

## Autenticação e Permissões

Quando o projeto chegar aos capítulos de autenticação, a GoList passará a distinguir usuários autenticados de usuários anônimos.

As operações sobre listas também passarão a respeitar permissões. Por exemplo:

* apenas usuários autenticados podem criar listas;
* apenas membros de uma lista podem visualizar seus itens;
* apenas usuários com permissão adequada podem convidar outros membros;
* apenas participantes autorizados podem alterar ou remover itens.

Essas regras aproximam a aplicação de cenários reais sem tornar o domínio excessivamente complexo.

## Eventos, SSE e Observabilidade

Nos capítulos finais, a GoList também servirá como base para estudar recursos mais avançados.

Eventos internos permitirão representar ações importantes, como criação de listas, inclusão de itens ou marcação de itens como comprados.

Server-Sent Events permitirão que clientes acompanhem alterações em tempo real. Esse recurso combina bem com a GoList porque listas compartilhadas precisam refletir mudanças feitas por outros participantes enquanto a aplicação está aberta.

Logging estruturado, métricas, health checks e readiness checks ajudarão a preparar a aplicação para execução em produção.

## Princípios do Projeto

A GoList seguirá alguns princípios durante todo o volume:

* usar prioritariamente a biblioteca padrão da linguagem;
* introduzir dependências externas apenas quando elas forem realmente úteis;
* evoluir a arquitetura de forma incremental;
* evitar abstrações prematuras;
* organizar o monólito em módulos com responsabilidades claras;
* separar `transport`, `application`, `domain` e `infrastructure` dentro dos módulos quando essa separação trouxer clareza;
* retornar respostas HTTP consistentes;
* escrever código Go simples, idiomático e testável;
* aproximar o projeto de uma aplicação real sem perder o foco didático.

Esses princípios orientam as decisões do projeto. A GoList deve crescer junto com o leitor: primeiro simples, depois organizada, testável, persistente, observável e pronta para ser executada em ambiente de produção.

## Colaboração com IA

Para usar IA como apoio de implementação sem perder consistência técnica, o projeto seguirá um fluxo de trabalho explícito.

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
