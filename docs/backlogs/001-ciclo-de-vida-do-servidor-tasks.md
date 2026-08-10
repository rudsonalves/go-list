# 006 — Tarefas para implementar o ciclo de vida do servidor

## Objetivo

Organizar a implementação das decisões registradas em
[`006-ciclo-de-vida-do-servidor.md`](006-ciclo-de-vida-do-servidor.md).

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

- [ ] Adicionar `ShutdownTimeout time.Duration` a `bootstrap.Config`.
- [ ] Carregar `SHUTDOWN_TIMEOUT_SECONDS` por meio de `envTime`.
- [ ] Aplicar o default de 10 segundos quando a variável não estiver definida.
- [ ] Validar que o timeout seja maior que zero.
- [ ] Testar uma configuração válida com timeout explícito.
- [ ] Testar o default de 10 segundos.
- [ ] Testar valor não inteiro no carregamento.
- [ ] Testar rejeição de zero.
- [ ] Testar rejeição de valor negativo.
- [ ] Adicionar `SHUTDOWN_TIMEOUT_SECONDS=10` a `.env.dev.example`.
- [ ] Adicionar `SHUTDOWN_TIMEOUT_SECONDS=10` a `.env.test.example`.
- [ ] Adicionar `SHUTDOWN_TIMEOUT_SECONDS=10` a `.env.stag.example`.
- [ ] Adicionar `SHUTDOWN_TIMEOUT_SECONDS=10` a `.env.prod.example`.

**Resultado esperado:** todos os ambientes possuem um prazo de shutdown
positivo, explícito nos exemplos e validado antes da abertura do banco.

### 2. Criar o contexto do ciclo de vida no entrypoint

**Dependência:** nenhuma dependência de código; pode ser preparada em paralelo
com a tarefa 1, mas sua integração depende da tarefa 5.

- [ ] Criar `signal.NotifyContext` a partir de `context.Background()`.
- [ ] Registrar `os.Interrupt` e `syscall.SIGTERM`.
- [ ] Alterar `run(args)` para `run(ctx, args)`.
- [ ] Entregar o contexto criado pelo entrypoint a `run`.
- [ ] Chamar `stop()` explicitamente depois que `run` terminar e antes do ramo
      que pode executar `os.Exit(1)`.
- [ ] Manter sinais adicionais interceptados enquanto `run` estiver em
      execução.
- [ ] Ajustar os testes e chamadas existentes para a nova assinatura de `run`.
- [ ] Preservar o log e o código de saída 1 para falhas reais.
- [ ] Preservar o teste subprocessado de flags inválidas.

**Resultado esperado:** `SIGINT` e `SIGTERM` cancelam um contexto controlável e
o registro dos sinais é liberado antes de qualquer saída explícita.

### 3. Modelar e testar os resultados do servidor HTTP

**Dependência:** nenhuma.

- [ ] Ampliar `httpServer` com `Shutdown(context.Context) error` e
      `Close() error`.
- [ ] Criar uma função pequena para normalizar o resultado de
      `ListenAndServe`.
- [ ] Tratar `nil` e `http.ErrServerClosed` como encerramento esperado.
- [ ] Envolver outros erros com o contexto `serve HTTP`, preservando a causa.
- [ ] Criar uma função pequena para normalizar o resultado de `Close`.
- [ ] Tratar `nil` e `http.ErrServerClosed` de `Close` como resultado esperado.
- [ ] Envolver outros erros de fechamento com contexto próprio e preservar a
      causa.
- [ ] Cobrir as funções de normalização com testes unitários.

**Resultado esperado:** resultados esperados e falhas reais de execução e
fechamento possuem semântica consistente antes da coordenação concorrente.

### 4. Implementar o encerramento gracioso

**Dependências:** tarefas 1 e 3.

- [ ] Alterar `serve` para receber `context.Context` e o timeout configurado.
- [ ] Executar `ListenAndServe` em uma goroutine.
- [ ] Publicar seu resultado em canal bufferizado com capacidade 1.
- [ ] Aguardar com `select` o resultado do servidor ou o cancelamento do
      contexto.
- [ ] Retornar imediatamente o resultado normalizado quando o servidor terminar
      antes do cancelamento.
- [ ] Não chamar `Shutdown` quando o servidor terminar primeiro.
- [ ] Ao receber o cancelamento, registrar `shutdown initiated`.
- [ ] Criar o contexto de shutdown a partir de `context.Background()`.
- [ ] Aplicar o timeout configurado ao novo contexto.
- [ ] Chamar `Shutdown` e manter o contexto de processo cancelado separado do
      contexto da drenagem.
- [ ] Após sucesso de `Shutdown`, aguardar a goroutine de `ListenAndServe`.
- [ ] Normalizar o resultado final do servidor.
- [ ] Registrar `shutdown completed` apenas quando a drenagem e o servidor
      terminarem sem erro.

**Resultado esperado:** o cancelamento interrompe novas conexões, permite a
drenagem dentro do prazo e não deixa a goroutine do servidor sem ser aguardada.

### 5. Implementar o fallback de fechamento forçado

**Dependência:** tarefa 4.

- [ ] Detectar qualquer erro devolvido por `Shutdown`, inclusive expiração do
      contexto.
- [ ] Registrar `graceful shutdown failed; forcing server close` sem ocultar o
      erro que motivou o fallback.
- [ ] Chamar `Close` somente após a falha de `Shutdown`.
- [ ] Aguardar o resultado da goroutine de `ListenAndServe` depois de `Close`.
- [ ] Combinar com `errors.Join` o erro de `Shutdown`, o erro normalizado de
      `Close` e o erro normalizado de `ListenAndServe`.
- [ ] Evitar componentes `nil` com mensagens artificiais no erro combinado.
- [ ] Garantir que `http.ErrServerClosed` não transforme o fallback em uma
      segunda falha.
- [ ] Não registrar `shutdown completed` no caminho forçado que retorna erro.

**Resultado esperado:** falha ou timeout da drenagem interrompe conexões
restantes, aguarda o servidor e preserva todas as causas relevantes.

### 6. Cobrir a coordenação com testes determinísticos

**Dependências:** tarefas 4 e 5.

- [ ] Substituir o stub síncrono atual por um double controlável por canais.
- [ ] Registrar no double quando `ListenAndServe` iniciar.
- [ ] Registrar quando `Shutdown` e `Close` forem chamados.
- [ ] Permitir que o teste controle o término de `ListenAndServe`.
- [ ] Testar falha de `ListenAndServe` anterior ao cancelamento.
- [ ] Testar término espontâneo com `nil`.
- [ ] Testar término espontâneo com `http.ErrServerClosed`.
- [ ] Testar cancelamento seguido de shutdown bem-sucedido.
- [ ] Verificar que `Shutdown` recebe um contexto ainda ativo.
- [ ] Verificar que o deadline do contexto de shutdown é compatível com o
      timeout informado.
- [ ] Testar que `serve` aguarda `ListenAndServe` depois de `Shutdown`.
- [ ] Testar falha direta de `Shutdown` acionando `Close`.
- [ ] Testar expiração do timeout acionando `Close`.
- [ ] Testar erro de `Close` com causa preservada.
- [ ] Testar erro do servidor durante o caminho forçado com causa preservada.
- [ ] Testar a combinação simultânea dos erros de shutdown, close e serve.
- [ ] Verificar que `Close` não é chamado no caminho gracioso.
- [ ] Verificar os logs de início, conclusão e fallback nos caminhos
      correspondentes.
- [ ] Usar canais para sincronização e temporizadores somente como limites de
      falha, sem `time.Sleep`, sinais reais ou portas de rede.

**Resultado esperado:** todos os caminhos concorrentes e de erro ficam
protegidos contra regressões sem depender de timing favorável.

### 7. Integrar o ciclo de vida ao composition root

**Dependências:** tarefas 1, 2, 4 e 5.

- [ ] Entregar `ctx` e `cfg.ShutdownTimeout` a `serve` em `run`.
- [ ] Manter `defer closeDB(db)` registrado antes da execução do servidor.
- [ ] Garantir que `run` só retorne depois que `serve` aguardar a goroutine.
- [ ] Confirmar por teste que o recurso compartilhado permanece disponível
      durante a drenagem e só é fechado depois que `serve` termina.
- [ ] Preservar a composição explícita das dependências em `cmd`.
- [ ] Confirmar que o encerramento normal retorna `nil` e não produz código de
      saída 1.
- [ ] Confirmar que falhas reais continuam chegando a `main`.

**Resultado esperado:** o servidor HTTP termina antes do pool do PostgreSQL e
o processo mantém o comportamento de saída esperado.

### 8. Documentar a operação e o limite externo

**Dependências:** tarefas 1, 4, 5 e 7.

- [ ] Documentar em `api/README.md` os sinais `SIGINT` e `SIGTERM`.
- [ ] Documentar `SHUTDOWN_TIMEOUT_SECONDS` e seu default de 10 segundos.
- [ ] Explicar que o timeout limita a drenagem das requisições em andamento.
- [ ] Documentar o fallback com fechamento forçado depois de falha ou timeout.
- [ ] Registrar que o ambiente de produção deve aguardar 20 segundos antes da
      interrupção forçada.
- [ ] Explicar que graceful shutdown não garante atualização sem
      indisponibilidade.
- [ ] Registrar como limitações a coordenação futura de SSE, WebSocket e
      conexões hijacked.
- [ ] Confirmar que não houve alteração do contrato HTTP nem necessidade de
      atualizar OpenAPI.

**Resultado esperado:** operadores conhecem os sinais, os dois limites e as
garantias e limitações do encerramento da instância.

### 9. Realizar a validação final

**Dependências:** tarefas 1 a 8.

- [ ] Executar `gofmt` nos arquivos Go alterados.
- [ ] Executar os testes próximos de `internal/bootstrap`.
- [ ] Executar os testes próximos de `cmd`.
- [ ] Executar `make check`.
- [ ] Executar `make test-race`.
- [ ] Confirmar que não foi adicionada dependência externa.
- [ ] Confirmar que não houve alteração de migration ou contrato HTTP.
- [ ] Revisar todos os critérios de aceite do backlog principal.
- [ ] Registrar limitações ou itens adiados encontrados durante a entrega.
- [ ] Marcar o backlog principal como concluído.
- [ ] Mover o backlog e esta checklist para `docs/backlog/api/closed/` depois da
      validação.

**Resultado esperado:** código, testes, configuração e documentação estão
consistentes, sem corrida detectada, e o backlog pode ser encerrado.

## Regra para conclusão das tarefas

Uma tarefa de implementação só deve ser marcada como concluída quando seus
testes próximos também estiverem concluídos. A validação final não substitui
os testes das tarefas anteriores; ela confirma a integração do conjunto.

Se a implementação revelar uma decisão nova que altere comportamento, ela
deve ser registrada primeiro no backlog principal antes da continuação.
