# AGENTS

Este arquivo orienta agentes de IA e colaboradores humanos na evolução da GoList.

## Objetivo do Projeto

A GoList é uma API HTTP em Go para listas de compras compartilhadas. O projeto evolui de forma incremental, começando simples e incorporando recursos de produção ao longo do desenvolvimento.

## Fonte de Verdade

1. docs/projeto.md: visão funcional, arquitetura e princípios.
2. README.md: resumo executivo e padrões de colaboração.
3. Este arquivo: regras de execução para IA.

Em caso de conflito, priorizar nesta ordem:

1. Segurança e consistência do domínio.
2. Contrato HTTP previsível.
3. Simplicidade e idiomática em Go.

## Diretrizes Técnicas

- Linguagem: Go.
- Estilo: código simples, legível e testável.
- Dependências: preferir biblioteca padrão; adicionar libs externas apenas com justificativa clara.
- Arquitetura alvo: monolito modular.
- Módulos iniciais: users, lists, items.
- Camadas por módulo quando necessário: transport, application, domain, infrastructure.
- Persistência alvo: PostgreSQL com database/sql.
- Migrations: arquivos versionados em migrations/.
- Regra de schema: criação e atualização do banco apenas via migrations.

## Contrato HTTP

- Resposta de sucesso: usar campo data.
- Resposta com metadados: usar data e meta.
- Resposta de erro: usar campo error com code e message.
- Garantir códigos HTTP coerentes com o tipo de erro.

## Checklist para Mudanças de IA

Antes de implementar:

1. Confirmar escopo e impacto no domínio.
2. Identificar camada correta da mudança.
3. Evitar abstrações prematuras.

Durante a implementação:

1. Manter separação de responsabilidades.
2. Preservar nomenclatura consistente com o domínio.
3. Tratar erros de domínio, validação e infraestrutura separadamente.

Ao finalizar:

1. Atualizar README e docs quando comportamento público mudar.
2. Incluir ou ajustar testes próximos da mudança.
3. Registrar limitações e próximos passos.

## Padrão de Entrega de Features

Para cada feature nova, aplicar a sequência:

1. Definir contrato HTTP.
2. Definir regras de domínio.
3. Implementar caso de uso.
4. Implementar adaptadores de transporte.
5. Implementar persistência/integração quando necessário.
6. Cobrir com testes.

## Fora de Escopo Inicial

- Microsserviços.
- Mensageria distribuída complexa.
- Frameworks pesados sem necessidade.
- Generalizações sem caso de uso real.

## Convenções de Decisão

Quando houver mais de uma alternativa válida, preferir a opção que maximize:

1. Clareza para leitura e manutenção.
2. Evolução incremental segura.
3. Baixo acoplamento entre módulos.
