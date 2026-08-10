# GoList

Produto em desenvolvimento para gerenciamento de listas de compras
compartilhadas, com API HTTP escrita em Go.

## Visão Geral

A GoList nasceu em paralelo ao texto *Go - Essencial Volume 2*, mas possui
identidade, arquitetura e roadmap próprios. O livro registra parte de sua
origem e futuramente apenas fará referência a decisões e trechos selecionados
do código.

O projeto está temporariamente congelado para revisão da arquitetura construída
durante essa primeira fase. Depois dessa revisão, seu desenvolvimento será
retomado como produto independente, sem precisar acompanhar a estrutura ou o
cronograma do livro.

O domínio central inclui:

- usuários;
- listas de compras;
- itens de listas;
- permissões por lista;
- compartilhamento e gestão de membros (etapas futuras);
- eventos e atualizações em tempo real via SSE (etapas futuras).

## Estado Atual

A implementação disponível cobre:

- cadastro de usuários;
- login com access token JWT e refresh token persistido;
- renovação de access token e logout;
- autenticação Bearer nas rotas protegidas;
- criação, listagem, consulta, atualização e remoção de listas;
- criação e atualização de itens;
- autorização baseada nos papéis `owner`, `editor` e `viewer`;
- persistência em PostgreSQL e migrations versionadas;
- middleware de request ID, logging, recuperação de panic e CORS;
- testes unitários e testes de integração dos repositórios SQL.

O CRUD de listas está completo. As operações de usuários e itens ainda são
parciais, e os fluxos de compartilhamento, anexos, SSE, observabilidade e
preparação para produção permanecem pendentes.

O inventário priorizado dessas lacunas está em
[`docs/pendencias.md`](docs/pendencias.md).

## Documentação

- Documento principal do projeto: docs/projeto.md
- Documentação da API (Markdown): docs/api.md
- API documentation (English): docs/api.en.md
- Swagger/OpenAPI: docs/swagger/openapi.yaml
- Guia de uso do Swagger: docs/swagger/README.md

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

Persistência:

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

## Encerramento da API

A API trata `SIGINT` — incluindo `Ctrl+C` — e `SIGTERM` como solicitações de
encerramento controlado. Ao receber o primeiro sinal, o servidor deixa de
aceitar novas conexões e aguarda as requisições HTTP em andamento terminarem.
O pool do PostgreSQL permanece disponível durante essa drenagem e só é fechado
depois que o servidor HTTP termina.

O prazo interno é configurado em segundos pela variável
`SHUTDOWN_TIMEOUT_SECONDS`. Quando ela não está definida, o valor padrão é 10
segundos. O valor deve ser um número inteiro maior que zero; valores inválidos
impedem a inicialização da aplicação.

Se a drenagem falhar ou não terminar dentro desse prazo, a aplicação força o
fechamento do servidor e das conexões restantes. Os logs registram o início e a
conclusão do encerramento gracioso ou, no caminho de falha, o acionamento desse
fechamento forçado.

O limite de parada configurado no ambiente de execução precisa ser maior que o
prazo interno. Em produção, o gerenciador de processos, contêiner ou plataforma
de deploy deve aguardar 20 segundos antes de interromper o processo à força.
Isso reserva 10 segundos para a drenagem padrão e mais 10 segundos para fechar
recursos e concluir a saída.

O encerramento gracioso protege as requisições da instância que está parando,
mas não garante uma atualização sem indisponibilidade. Essa garantia exige
coordenação externa, como múltiplas instâncias, balanceamento, health checks e
retirada da instância antes da parada.

O ciclo atual também não coordena conexões SSE, WebSocket ou conexões HTTP
obtidas por hijacking. Quando esses mecanismos forem implementados, precisarão
de registro e encerramento próprios.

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
