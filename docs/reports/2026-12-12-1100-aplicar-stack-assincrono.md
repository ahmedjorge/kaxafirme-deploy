# Aplicar uma stack sem 504 do gateway (v1.9.2)

## Problema

Ao aplicar `flowdocs-prod`, o browser recebeu «O gateway excedeu o tempo de espera» depois de a migration
arrancar; a stack acabou por ficar ativa sozinha. O pedido `PUT /stacks/:id` com `redeploy` esperava o deploy
completo (pull, migration até 2 min, healthchecks). O nginx da instância espera 3600 s, mas um proxy à frente
(do host) corta antes; o deploy continuava no servidor, sem que a UI soubesse do resultado.

## Alterações

- Servidor: `update` com `redeploy` corre o deploy em segundo plano (`executeAppliedRedeploy`), como `start` e
  `redeploy` já faziam, com o mesmo guard de operação; publica `success`/`error` em realtime e atualiza a lista.
- App: `waitForStackRedeploy` (em `StackApplyProgress.tsx`) e o `StackDialog` mantêm o diálogo aberto com o
  progresso até ao resultado; um erro fica visível no diálogo.

Versão `v1.9.1` → `v1.9.2` (correção compatível).

## Validações

- App: `StackApplyProgress.test.tsx` (2), `StackDialog.test.tsx` e `StackWizard.test.tsx` (28) passam; `tsc` sem erros.
- Servidor: `node --test src/modules/stacks/*.spec.ts` 252/252; `tsc` sem erros novos.
- Sem verificação no servidor real; confirmar no próximo «Aplicar» de uma stack com deploy longo.
