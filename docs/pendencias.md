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
