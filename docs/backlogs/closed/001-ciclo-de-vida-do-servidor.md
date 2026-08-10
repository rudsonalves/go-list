# 006 — Ciclo de vida e encerramento gracioso do servidor

## Objetivo

Permitir que a API responda a solicitações de parada de forma previsível,
interrompendo a aceitação de novas conexões, oferecendo uma janela limitada
para as requisições em andamento terminarem e liberando o pool do PostgreSQL
somente depois do encerramento do servidor HTTP.

Este backlog cobre o encerramento de uma instância. A substituição do binário
ou contêiner e a disponibilidade durante uma atualização continuam sob a
responsabilidade do ambiente de execução.

## Prioridade

**P0 — operação básica.** O item detalha a parte de graceful shutdown já
registrada em `api/docs/pendencias.md` na seção de robustez do servidor HTTP.

## Estado anterior à implementação

- `main` chama `run` sem um contexto que represente o ciclo do processo;
- `serve` chama `ListenAndServe` de forma bloqueante e apenas normaliza
  `http.ErrServerClosed`;
- `httpServer` expõe somente `ListenAndServe`;
- não há captura explícita de `SIGINT` ou `SIGTERM`;
- não há prazo configurável para drenar requisições;
- o pool do banco é fechado por `defer` em `run`, o que já fornece a ordem
  adequada desde que `serve` só retorne depois que o servidor HTTP terminar;
- os arquivos `.env.*.example` não documentam um prazo de shutdown.

Sem coordenação, uma atualização, reinício ou parada do processo pode
interromper requisições em andamento e produzir respostas incompletas.

## Regras propostas

1. `main` deve converter `os.Interrupt` (`SIGINT`) e `syscall.SIGTERM` em
   cancelamento por meio de `signal.NotifyContext`.
2. `run` deve receber o contexto do processo e entregá-lo à orquestração do
   servidor.
3. `ListenAndServe` deve executar enquanto o fluxo principal aguarda o término
   espontâneo do servidor ou o cancelamento do contexto.
4. Um erro de `ListenAndServe` anterior ao cancelamento deve encerrar a
   aplicação e preservar sua causa.
5. Após o cancelamento, `Shutdown` deve receber um novo contexto, ainda ativo,
   criado com `context.Background()` e o prazo próprio de encerramento.
6. `http.ErrServerClosed` deve ser tratado como resultado esperado de
   `ListenAndServe` e `Close`.
7. Se `Shutdown` falhar ou exceder o prazo, `Close` deve interromper as
   conexões restantes como último recurso.
8. A aplicação deve aguardar o término da goroutine de `ListenAndServe` antes
   de retornar de `serve` e liberar recursos compartilhados.
9. O pool do PostgreSQL deve permanecer aberto durante a drenagem e ser
   fechado somente quando `serve` terminar.
10. Erros de `Shutdown`, `Close` e `ListenAndServe` devem ser preservados sem
    esconder a falha que iniciou o encerramento forçado.

## Escopo

- adicionar `ShutdownTimeout time.Duration` à configuração da aplicação;
- carregar `SHUTDOWN_TIMEOUT_SECONDS`, com default inicial proposto de 10
  segundos;
- rejeitar prazo igual ou inferior a zero durante o bootstrap;
- documentar a variável nos quatro arquivos `.env.*.example`;
- criar o contexto de sinais no entrypoint e encerrá-lo explicitamente antes
  de um possível `os.Exit`;
- alterar a assinatura de `run` para receber `context.Context`;
- ampliar a interface interna do servidor com `Shutdown(context.Context)` e
  `Close()`;
- implementar a coordenação concorrente entre `ListenAndServe`, cancelamento,
  `Shutdown` e `Close`;
- manter a criação e a orquestração no package `cmd`, sem introduzir regra de
  domínio ou nova dependência externa;
- cobrir configuração, caminhos de encerramento e ordem de liberação com
  testes determinísticos;
- atualizar a documentação operacional da API com os sinais aceitos, o prazo
  interno e sua relação com o limite imposto pelo ambiente.

## Fora de escopo

- adicionar `ReadHeaderTimeout`, `WriteTimeout` ou `IdleTimeout`;
- limitar o tamanho do corpo das requisições;
- implementar liveness, readiness ou retirada da instância de um balanceador;
- garantir atualização sem indisponibilidade em ambiente de instância única;
- configurar ou executar a substituição do binário/contêiner;
- cancelar antecipadamente handlers HTTP que já estejam em execução;
- coordenar SSE, WebSocket, conexões com hijacking ou outros fluxos de longa
  duração;
- definir estratégia de migrations compatível com rolling deployment.

Esses itens podem depender desta base, mas devem permanecer em backlogs
separados para evitar ampliar a mudança.

## Proposta de execução

### Etapa 1 — Configuração do prazo

1. Adicionar `ShutdownTimeout` a `bootstrap.Config`.
2. Ler `SHUTDOWN_TIMEOUT_SECONDS` com o mesmo padrão usado pelas demais
   durações.
3. Validar que o valor seja maior que zero.
4. Cobrir default, valor explícito, valor não inteiro, zero e valor negativo.
5. Atualizar `.env.dev.example`, `.env.test.example`, `.env.stag.example` e
   `.env.prod.example`.

### Etapa 2 — Contexto do processo

1. Criar em `main` um `signal.NotifyContext` para `os.Interrupt` e
   `syscall.SIGTERM`.
2. Alterar `run(args)` para `run(ctx, args)`.
3. Chamar `stop()` explicitamente antes do ramo que pode executar `os.Exit`,
   pois `os.Exit` não executa funções adiadas.
4. Preservar o comportamento atual de log e código de saída para falhas reais.

### Etapa 3 — Orquestração do servidor

1. Estender `httpServer` com `Shutdown(context.Context) error` e
   `Close() error`.
2. Executar `ListenAndServe` em uma goroutine e publicar seu resultado em um
   canal bufferizado de capacidade 1.
3. Aguardar, com `select`, o resultado do servidor ou `ctx.Done()`.
4. Se o servidor terminar primeiro, normalizar e retornar seu resultado sem
   chamar `Shutdown`.
5. Se o contexto terminar primeiro, criar um novo contexto com
   `context.WithTimeout(context.Background(), shutdownTimeout)` e chamar
   `Shutdown`.
6. Se `Shutdown` falhar, chamar `Close`, aguardar `ListenAndServe` e combinar
   os erros relevantes com `errors.Join`.
7. Se `Shutdown` funcionar, ainda assim aguardar `ListenAndServe` terminar
   antes de retornar.

### Etapa 4 — Integração e ordem de recursos

1. Entregar `ctx` e `cfg.ShutdownTimeout` a `serve` no composition root.
2. Manter `defer closeDB(db)` registrado em `run`, garantindo a ordem:
   servidor HTTP, requisições ativas, pool do banco e fim da aplicação.
3. Registrar a inicialização normalmente; não tratar uma parada solicitada
   como erro da aplicação.

### Etapa 5 — Testes e documentação operacional

1. Substituir o stub atual por um double controlável por canais.
2. Testar cancelamento sem enviar sinais reais nem abrir porta de rede.
3. Usar canais para sincronização e temporizadores apenas como limites contra
   travamento, sem `time.Sleep`.
4. Atualizar `api/README.md` com a política de shutdown e orientar que o prazo
   externo seja maior que `SHUTDOWN_TIMEOUT_SECONDS`.
5. Executar `make check` e, especialmente, `make test-race` para validar a
   coordenação concorrente.

## Cenários de teste obrigatórios

| Cenário | Resultado esperado |
| --- | --- |
| `ListenAndServe` falha antes do cancelamento | retorna erro com contexto `serve HTTP` e causa preservada |
| servidor termina com `http.ErrServerClosed` | retorna `nil` |
| contexto é cancelado com requisição em andamento | chama `Shutdown` e aguarda o servidor terminar |
| shutdown conclui no prazo | retorna `nil` e não chama `Close` |
| shutdown falha ou expira | chama `Close`, aguarda o servidor e retorna a falha de shutdown |
| `Close` também falha | preserva erros de shutdown e close |
| servidor devolve erro durante o caminho forçado | preserva também o erro de serve |
| timeout configurado é zero ou negativo | bootstrap falha antes de abrir o banco |
| timeout configurado não é inteiro | carregamento informa a variável inválida |
| pool é necessário durante a drenagem | banco permanece disponível até `serve` terminar |

## Critérios de aceite

- `Ctrl+C`, `SIGINT` e `SIGTERM` iniciam o mesmo encerramento controlado;
- novas conexões deixam de ser aceitas quando `Shutdown` começa;
- requisições HTTP em andamento recebem até o prazo configurado para terminar;
- `Shutdown` nunca recebe o contexto de processo já cancelado;
- a expiração ou falha de `Shutdown` aciona `Close` como fallback;
- a goroutine de `ListenAndServe` sempre é aguardada nos caminhos de shutdown;
- `http.ErrServerClosed` não produz log de falha nem código de saída 1;
- falhas reais preservam suas causas e encerram a aplicação com erro;
- o PostgreSQL só é fechado depois que o servidor deixa de executar;
- o prazo possui default, validação, testes e exemplos de ambiente;
- os testes não dependem de sinais reais, portas, sleeps ou timing favorável;
- `make check` e `make test-race` passam.

## Dependências e impactos

- não exige migration nem alteração do contrato HTTP;
- não exige biblioteca externa: `context`, `errors`, `net/http`, `os/signal`,
  `syscall` e `time` pertencem à biblioteca padrão;
- prepara a API para health/readiness, streaming e deploy, mas não implementa
  essas capacidades;
- o limite do gerenciador de processos ou da plataforma deve ser configurado
  com margem superior ao prazo interno. Como referência inicial, um shutdown
  interno de 10 segundos requer um limite externo maior que 10 segundos.

## Riscos e cuidados

- reutilizar o contexto cancelado em `Shutdown` elimina a janela de drenagem;
- não aguardar a goroutine pode liberar o banco enquanto handlers ainda o
  utilizam;
- usar canal sem buffer pode deixar a goroutine bloqueada ao publicar o erro;
- tratar `Close` como primeira opção interrompe requisições que poderiam
  terminar normalmente;
- configurar o prazo interno acima do limite externo permite que o ambiente
  aplique `SIGKILL` antes da limpeza;
- `Shutdown` não encerra automaticamente conexões hijacked nem cancela todos
  os handlers ativos; futuras conexões persistentes precisarão de coordenação
  própria.

## Questões em aberto

Nenhuma. As decisões necessárias para iniciar a implementação foram fechadas.

## Decisões

### 2026-08-10 — Timeout padrão de shutdown

**Decisão:** usar 10 segundos como valor padrão de
`SHUTDOWN_TIMEOUT_SECONDS` em `dev`, `test`, `stag` e `prod`.

**Motivo:** as operações HTTP atuais são curtas e não existem conexões SSE ou
WebSocket. Dez segundos oferecem uma janela inicial simples e suficiente para
drenagem, sem prolongar excessivamente uma parada.

**Consequências:** a configuração poderá sobrescrever o valor por ambiente;
zero e valores negativos impedirão a inicialização; o prazo externo de parada
deverá ser superior a 10 segundos.

### 2026-08-10 — Limite externo de parada

**Decisão:** configurar o ambiente de produção para aguardar 20 segundos antes
de forçar o encerramento do processo.

**Motivo:** o limite oferece 10 segundos para o shutdown interno e mais 10
segundos de margem para fechar recursos, registrar eventuais falhas e concluir
a saída do processo.

**Consequências:** a configuração futura do Docker, `systemd` ou plataforma de
deploy deverá aplicar o limite de 20 segundos; o timeout interno padrão deverá
permanecer menor que esse limite.

### 2026-08-10 — Política para sinais adicionais

**Decisão:** depois que o primeiro `SIGINT` ou `SIGTERM` iniciar o shutdown, a
aplicação continuará aguardando a drenagem pelo prazo interno mesmo que receba
outro sinal do mesmo tipo.

**Motivo:** manter uma política previsível protege as requisições em andamento
e evita que uma segunda interrupção local encerre o processo no meio da
drenagem.

**Consequências:** um segundo `Ctrl+C` não produzirá saída imediata; o fallback
com `Close` será acionado se o shutdown interno falhar ou expirar, e a
interrupção externa forçada permanecerá sob responsabilidade do ambiente após
20 segundos.

### 2026-08-10 — Logs operacionais do shutdown

**Decisão:** registrar nesta entrega o início e a conclusão do shutdown, além
da falha do encerramento gracioso e do acionamento de `Close`.

**Motivo:** esses eventos são necessários para diagnosticar paradas e
atualizações da API e podem usar o pacote `log` já adotado, sem depender da
futura migração para logging estruturado.

**Consequências:** a implementação deverá emitir logs equivalentes a
`shutdown initiated`, `shutdown completed` e
`graceful shutdown failed; forcing server close`; sinais adicionais não
precisam gerar logs próprios e a infraestrutura geral de logging permanece
inalterada.

Use o formato:

```text
### AAAA-MM-DD — Título

Decisão:
Motivo:
Consequências:
```

## Acompanhamento

**Estado:** Concluído em 2026-08-10.

**Tasks:**
[`001-ciclo-de-vida-do-servidor-tasks.md`](001-ciclo-de-vida-do-servidor-tasks.md).

**Validação:** os testes próximos de `internal/bootstrap` e `cmd`, `make check`
e `make test-race` foram executados com sucesso.

**Limitações e itens adiados:** permanecem fora desta entrega a retirada da
instância de balanceadores, health checks, atualização sem indisponibilidade e
a coordenação de SSE, WebSocket e conexões hijacked. Esses itens estão
registrados na seção “Fora de escopo”.
