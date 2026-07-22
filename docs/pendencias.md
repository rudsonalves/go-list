# Pendências do Projeto

Este documento registra limitações conhecidas e melhorias planejadas que ainda
não fazem parte do comportamento implementado da GoList.

## Suporte a múltiplas origens CORS

**Status:** pendente

### Contexto

A configuração atual utiliza uma única variável `ALLOWED_ORIGIN`, e o
middleware CORS compara a origem da requisição com um único valor. No ambiente
de desenvolvimento, isso exige escolher entre autorizar o frontend web, em
`http://localhost:5173`, ou o Swagger UI, em `http://localhost:8081`.

Aplicações mobile nativas não são afetadas por CORS. A restrição é aplicada por
navegadores a clientes web executados em uma origem diferente da API.

### Impacto atual

- Com `ALLOWED_ORIGIN=http://localhost:8081`, o Swagger UI pode chamar a API,
  mas o frontend web em `http://localhost:5173` é bloqueado pelo navegador.
- Com `ALLOWED_ORIGIN=http://localhost:5173`, o frontend web pode chamar a API,
  mas as requisições executadas pelo Swagger UI são bloqueadas.
- A troca do valor exige reiniciar a aplicação.

### Solução planejada

1. Substituir ou complementar `ALLOWED_ORIGIN` por uma configuração que aceite
   uma lista explícita, por exemplo:

   ```env
   ALLOWED_ORIGINS=http://localhost:5173,http://localhost:8081
   ```

2. Fazer o bootstrap interpretar e validar a lista de origens.
3. Alterar o middleware CORS para devolver `Access-Control-Allow-Origin`
   somente quando a origem recebida estiver na lista permitida.
4. Manter a lista restrita a origens conhecidas, especialmente em staging e
   produção; não combinar credenciais com origem curinga (`*`).
5. Atualizar os arquivos `.env.*.example` e a documentação de configuração.

### Critérios de conclusão

- Frontend web e Swagger UI funcionam simultaneamente no ambiente de
  desenvolvimento.
- Origens não cadastradas continuam sem receber autorização CORS.
- Requisições sem header `Origin`, como as de clientes mobile nativos e outros
  clientes HTTP, continuam funcionando normalmente.
- Requisições preflight `OPTIONS` devolvem os headers CORS corretos apenas para
  origens autorizadas.
- Testes cobrem origem permitida, origem não permitida, múltiplas origens,
  preflight e requisição sem `Origin`.

## Autenticação das aplicações clientes com app token

**Status:** pendente

### Contexto

A autenticação atual recebe um `client_id` no login e registra esse
identificador nos access e refresh tokens. O `client_id` identifica a aplicação
cliente, mas não é secreto: uma aplicação não autorizada pode copiar um valor
conhecido e apresentá-lo à API.

Uma evolução possível é associar a cada cliente um `app_token`, também chamado
de `client_secret`. Essa credencial acrescentaria autenticação da aplicação,
separada da autenticação do usuário realizada pelo access token.

### Impacto atual

- A API restringe a emissão a identificadores configurados, mas não comprova
  que a requisição partiu da aplicação correspondente.
- Conhecer um `client_id` aceito é suficiente para apresentá-lo durante o
  login.
- Não existe atualmente uma credencial de aplicação que possa ser rotacionada,
  revogada ou auditada independentemente das credenciais dos usuários.

### Solução planejada

1. Persistir aplicações clientes com `client_id`, hash do `app_token`, estado
   de ativação e datas de criação e revogação.
2. Receber `client_id` e `app_token` em headers próprios, sem incluir o segredo
   no corpo, em URLs, logs, claims JWT ou mensagens de erro.
3. Criar um caso de uso para autenticar a aplicação e um middleware que coloque
   o cliente autenticado no contexto da requisição.
4. Exigir a autenticação da aplicação no login, refresh, logout e nas rotas de
   negócio.
5. Nas rotas protegidas, comparar o cliente autenticado pelo `app_token` com o
   `client_id` registrado no access token.
6. Na renovação, comparar o cliente autenticado com o `client_id` persistido no
   registro do refresh token e preservar esse identificador no novo access
   token.
7. Permitir rotação e revogação do `app_token` sem armazenar seu valor original.
8. Manter credenciais diferentes para cada integração, incluindo Swagger UI,
   aplicação web, clientes móveis e serviços controlados.

Uma proposta de transporte é:

```http
X-Client-ID: golist-mobile
X-App-Token: <credencial-da-aplicacao>
Authorization: Bearer <access-token-do-usuario>
```

O header `Authorization` não participa do login e não é necessário no refresh
ou logout; nessas operações, a credencial do usuário é, respectivamente, a
senha ou o refresh token. `X-Client-ID` e `X-App-Token` autenticam a aplicação
em todos esses fluxos.

### Limitações de segurança

Um segredo mantido por um serviço controlado pela organização pode receber
proteção efetiva. Em aplicações móveis distribuídas, frontends web e Swagger UI
executado no navegador, o `app_token` pode ser extraído do pacote, do
JavaScript ou da memória do processo.

Nesses clientes públicos, a solução bloqueia requisições sem uma credencial
conhecida e permite separar, auditar e revogar integrações, mas não prova de
forma absoluta que a requisição partiu do aplicativo legítimo. A implementação
não deve ser apresentada como substituta de mecanismos mais fortes, como
attestation da plataforma, mTLS entre serviços ou fluxos OAuth apropriados.

### Critérios de conclusão

- Requisições sem credenciais de aplicação válidas recebem `401 Unauthorized`.
- O valor original do `app_token` não é persistido nem exposto em logs,
  respostas ou claims.
- Access tokens só são aceitos quando sua claim `client_id` corresponde ao
  cliente autenticado na requisição.
- Refresh tokens só podem ser renovados pelo cliente ao qual foram emitidos.
- Revogar ou desativar um cliente impede novos logins, renovações e acessos à
  API.
- A rotação de um `app_token` possui procedimento definido e cobertura de
  testes.
- Testes cobrem credenciais ausentes, inválidas, revogadas, clientes
  incompatíveis e fluxos válidos de login, refresh, logout e acesso protegido.

## Rotação e detecção de reutilização de refresh tokens

**Status:** pendente

### Contexto

A implementação atual mantém o mesmo refresh token até sua expiração ou
revogação. Isso preserva um fluxo simples, mas uma credencial capturada pode ser
reutilizada durante essa janela.

### Solução planejada

1. Rotacionar o refresh token depois de cada renovação bem-sucedida.
2. Registrar uma família para relacionar as credenciais sucessoras.
3. Aceitar cada valor uma única vez e manter os registros consumidos até o fim
   da família.
4. Detectar reutilização e revogar toda a família quando um token consumido
   reaparecer.
5. Usar bloqueio e transação para impedir duas renovações concorrentes.
6. Definir a recuperação quando a rotação for confirmada, mas a emissão ou a
   entrega do novo access token falhar.

### Critérios de conclusão

- Duas requisições concorrentes não criam sucessores ativos diferentes.
- Um token consumido não pode renovar novamente a autenticação.
- A reutilização revoga toda a família sem revelar detalhes ao cliente.
- A expiração máxima da autenticação não é ampliada indefinidamente.
- Testes de integração cobrem concorrência, rollback e reutilização.
