# 006 — Tarefas para implementar o ciclo de vida do servidor

## Objetivo

Organizar a implementação das decisões registradas em
[`001-ciclo-de-vida-do-servidor.md`](001-ciclo-de-vida-do-servidor.md).

Este documento é uma checklist de execução. O escopo, os riscos, os critérios
de aceite e os motivos das decisões permanecem no backlog principal.

## Decisões já tomadas

- `SHUTDOWN_TIMEOUT_SECONDS` terá default de 10 segundos em todos os
  ambientes;
- o ambiente de produção aguardará 20 segundos antes de forçar a parada;
- sinais adicionais não interromperão a drenagem já iniciada;
- a entrega registrará o início e a conclusão do shutdown e o acionamento do
  fechamento forçado;
- `Close` será usado somente depois de falha ou expiração de `Shutdown`;
- o pool do PostgreSQL permanecerá aberto até o servidor HTTP terminar.

## Ordem de execução

### 1. Adicionar a configuração do timeout de shutdown

**Dependência:** decisões fechadas no backlog principal.

- [x] Adicionar `ShutdownTimeout time.Duration` a `bootstrap.Config`.
- [x] Carregar `SHUTDOWN_TIMEOUT_SECONDS` por meio de `envTime`.
- [x] Aplicar o default de 10 segundos quando a variável não estiver definida.
- [x] Validar que o timeout seja maior que zero.
- [x] Testar uma configuração válida com timeout explícito.
- [x] Testar o default de 10 segundos.
- [x] Testar valor não inteiro no carregamento.
- [x] Testar rejeição de zero.
- [x] Testar rejeição de valor negativo.
- [x] Adicionar `SHUTDOWN_TIMEOUT_SECONDS=10` a `.env.dev.example`.
- [x] Adicionar `SHUTDOWN_TIMEOUT_SECONDS=10` a `.env.test.example`.
- [x] Adicionar `SHUTDOWN_TIMEOUT_SECONDS=10` a `.env.stag.example`.
- [x] Adicionar `SHUTDOWN_TIMEOUT_SECONDS=10` a `.env.prod.example`.

**Resultado esperado:** todos os ambientes possuem um prazo de shutdown
positivo, explícito nos exemplos e validado antes da abertura do banco.

### 2. Criar o contexto do ciclo de vida no entrypoint

**Dependência:** nenhuma dependência de código; pode ser preparada em paralelo
com a tarefa 1, mas sua integração depende da tarefa 5.

- [x] Criar `signal.NotifyContext` a partir de `context.Background()`.
- [x] Registrar `os.Interrupt` e `syscall.SIGTERM`.
- [x] Alterar `run(args)` para `run(ctx, args)`.
- [x] Entregar o contexto criado pelo entrypoint a `run`.
- [x] Chamar `stop()` explicitamente depois que `run` terminar e antes do ramo
      que pode executar `os.Exit(1)`.
- [x] Manter sinais adicionais interceptados enquanto `run` estiver em
      execução.
- [x] Ajustar os testes e chamadas existentes para a nova assinatura de `run`.
- [x] Preservar o log e o código de saída 1 para falhas reais.
- [x] Preservar o teste subprocessado de flags inválidas.

**Resultado esperado:** `SIGINT` e `SIGTERM` cancelam um contexto controlável e
o registro dos sinais é liberado antes de qualquer saída explícita.

### 3. Modelar e testar os resultados do servidor HTTP

**Dependência:** nenhuma.

- [x] Ampliar `httpServer` com `Shutdown(context.Context) error` e
      `Close() error`.
- [x] Criar uma função pequena para normalizar o resultado de
      `ListenAndServe`.
- [x] Tratar `nil` e `http.ErrServerClosed` como encerramento esperado.
- [x] Envolver outros erros com o contexto `serve HTTP`, preservando a causa.
- [x] Criar uma função pequena para normalizar o resultado de `Close`.
- [x] Tratar `nil` e `http.ErrServerClosed` de `Close` como resultado esperado.
- [x] Envolver outros erros de fechamento com contexto próprio e preservar a
      causa.
- [x] Cobrir as funções de normalização com testes unitários.

**Resultado esperado:** resultados esperados e falhas reais de execução e
fechamento possuem semântica consistente antes da coordenação concorrente.

### 4. Implementar o encerramento gracioso

**Dependências:** tarefas 1 e 3.

- [x] Alterar `serve` para receber `context.Context` e o timeout configurado.
- [x] Executar `ListenAndServe` em uma goroutine.
- [x] Publicar seu resultado em canal bufferizado com capacidade 1.
- [x] Aguardar com `select` o resultado do servidor ou o cancelamento do
      contexto.
- [x] Retornar imediatamente o resultado normalizado quando o servidor terminar
      antes do cancelamento.
- [x] Não chamar `Shutdown` quando o servidor terminar primeiro.
- [x] Ao receber o cancelamento, registrar `shutdown initiated`.
- [x] Criar o contexto de shutdown a partir de `context.Background()`.
- [x] Aplicar o timeout configurado ao novo contexto.
- [x] Chamar `Shutdown` e manter o contexto de processo cancelado separado do
      contexto da drenagem.
- [x] Após sucesso de `Shutdown`, aguardar a goroutine de `ListenAndServe`.
- [x] Normalizar o resultado final do servidor.
- [x] Registrar `shutdown completed` apenas quando a drenagem e o servidor
      terminarem sem erro.

**Resultado esperado:** o cancelamento interrompe novas conexões, permite a
drenagem dentro do prazo e não deixa a goroutine do servidor sem ser aguardada.

### 5. Implementar o fallback de fechamento forçado

**Dependência:** tarefa 4.

- [x] Detectar qualquer erro devolvido por `Shutdown`, inclusive expiração do
      contexto.
- [x] Registrar `graceful shutdown failed; forcing server close` sem ocultar o
      erro que motivou o fallback.
- [x] Chamar `Close` somente após a falha de `Shutdown`.
- [x] Aguardar o resultado da goroutine de `ListenAndServe` depois de `Close`.
- [x] Combinar com `errors.Join` o erro de `Shutdown`, o erro normalizado de
      `Close` e o erro normalizado de `ListenAndServe`.
- [x] Evitar componentes `nil` com mensagens artificiais no erro combinado.
- [x] Garantir que `http.ErrServerClosed` não transforme o fallback em uma
      segunda falha.
- [x] Não registrar `shutdown completed` no caminho forçado que retorna erro.

**Resultado esperado:** falha ou timeout da drenagem interrompe conexões
restantes, aguarda o servidor e preserva todas as causas relevantes.

### 6. Cobrir a coordenação com testes determinísticos

**Dependências:** tarefas 4 e 5.

- [x] Substituir o stub síncrono atual por um double controlável por canais.
- [x] Registrar no double quando `ListenAndServe` iniciar.
- [x] Registrar quando `Shutdown` e `Close` forem chamados.
- [x] Permitir que o teste controle o término de `ListenAndServe`.
- [x] Testar falha de `ListenAndServe` anterior ao cancelamento.
- [x] Testar término espontâneo com `nil`.
- [x] Testar término espontâneo com `http.ErrServerClosed`.
- [x] Testar cancelamento seguido de shutdown bem-sucedido.
- [x] Verificar que `Shutdown` recebe um contexto ainda ativo.
- [x] Verificar que o deadline do contexto de shutdown é compatível com o
      timeout informado.
- [x] Testar que `serve` aguarda `ListenAndServe` depois de `Shutdown`.
- [x] Testar falha direta de `Shutdown` acionando `Close`.
- [x] Testar expiração do timeout acionando `Close`.
- [x] Testar erro de `Close` com causa preservada.
- [x] Testar erro do servidor durante o caminho forçado com causa preservada.
- [x] Testar a combinação simultânea dos erros de shutdown, close e serve.
- [x] Verificar que `Close` não é chamado no caminho gracioso.
- [x] Verificar os logs de início, conclusão e fallback nos caminhos
      correspondentes.
- [x] Usar canais para sincronização e temporizadores somente como limites de
      falha, sem `time.Sleep`, sinais reais ou portas de rede.

**Resultado esperado:** todos os caminhos concorrentes e de erro ficam
protegidos contra regressões sem depender de timing favorável.

### 7. Integrar o ciclo de vida ao composition root

**Dependências:** tarefas 1, 2, 4 e 5.

- [x] Entregar `ctx` e `cfg.ShutdownTimeout` a `serve` em `run`.
- [x] Manter `defer closeDB(db)` registrado antes da execução do servidor.
- [x] Garantir que `run` só retorne depois que `serve` aguardar a goroutine.
- [x] Confirmar por teste que o recurso compartilhado permanece disponível
      durante a drenagem e só é fechado depois que `serve` termina.
- [x] Preservar a composição explícita das dependências em `cmd`.
- [x] Confirmar que o encerramento normal retorna `nil` e não produz código de
      saída 1.
- [x] Confirmar que falhas reais continuam chegando a `main`.

**Resultado esperado:** o servidor HTTP termina antes do pool do PostgreSQL e
o processo mantém o comportamento de saída esperado.

### 8. Documentar a operação e o limite externo

**Dependências:** tarefas 1, 4, 5 e 7.

- [x] Documentar em `README.md` os sinais `SIGINT` e `SIGTERM`.
- [x] Documentar `SHUTDOWN_TIMEOUT_SECONDS` e seu default de 10 segundos.
- [x] Explicar que o timeout limita a drenagem das requisições em andamento.
- [x] Documentar o fallback com fechamento forçado depois de falha ou timeout.
- [x] Registrar que o ambiente de produção deve aguardar 20 segundos antes da
      interrupção forçada.
- [x] Explicar que graceful shutdown não garante atualização sem
      indisponibilidade.
- [x] Registrar como limitações a coordenação futura de SSE, WebSocket e
      conexões hijacked.
- [x] Confirmar que não houve alteração do contrato HTTP nem necessidade de
      atualizar OpenAPI.

**Resultado esperado:** operadores conhecem os sinais, os dois limites e as
garantias e limitações do encerramento da instância.

### 9. Realizar a validação final

**Dependências:** tarefas 1 a 8.

- [x] Executar `gofmt` nos arquivos Go alterados.
- [x] Executar os testes próximos de `internal/bootstrap`.
- [x] Executar os testes próximos de `cmd`.
- [x] Executar `make check`.
- [x] Executar `make test-race`.
- [x] Confirmar que não foi adicionada dependência externa.
- [x] Confirmar que não houve alteração de migration ou contrato HTTP.
- [x] Revisar todos os critérios de aceite do backlog principal.
- [x] Registrar limitações ou itens adiados encontrados durante a entrega.
- [x] Marcar o backlog principal como concluído.
- [x] Mover o backlog e esta checklist para `docs/backlogs/closed/` depois da
      validação.

**Resultado esperado:** código, testes, configuração e documentação estão
consistentes, sem corrida detectada, e o backlog pode ser encerrado.

## Regra para conclusão das tarefas

Uma tarefa de implementação só deve ser marcada como concluída quando seus
testes próximos também estiverem concluídos. A validação final não substitui
os testes das tarefas anteriores; ela confirma a integração do conjunto.

Se a implementação revelar uma decisão nova que altere comportamento, ela
deve ser registrada primeiro no backlog principal antes da continuação.
