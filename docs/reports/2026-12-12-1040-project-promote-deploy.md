# PROJECT do promote.yml aplicado no deploy de stacks Git (v1.9.1)

## Problema

A stack `flowdocs-dev` falhou com `manifest for brainsoftstp/private:flowdocs-backend-main-v1.18.12 not found`.
O FlowDocs publica `flowdocs-deploy-<serviço>-<stage>-<versão>` (`project` do `promote.yml`), mas a stack tinha
`PROJECT=flowdocs` guardado de um template antigo. O Kaxafirme preserva valores guardados e o redeploy só
atualiza STAGE/VERSION, por isso corrigir o template não bastava e a mensagem não apontava a causa.

## Alterações

- `promote-project.ts` (`promoteProjectScript`): no script de deploy Git, depois do bloco da VERSION, lê a chave
  de topo `project:` do `promote.yml` (formato de tag Docker, com ou sem aspas/comentário) e, se o ficheiro de
  ambiente já declara `PROJECT` com outro valor, reescreve só essa linha e regista `PROJECT: antigo -> novo`.
  Não acrescenta `PROJECT`, não atua em stacks adotadas nem sem `promote.yml`. Coerente com `bin/src/env.sh`,
  onde o `project` do `promote.yml` já tem precedência sobre o `.env`.
- `IMAGE_PULL_HINT`: pista fixa no log quando o pull falha (tag inexistente → confirmar publicação e
  PROJECT/STAGE/VERSION). Não repete valores do ambiente.
- `docs/env-templates.md` atualizado. Versão `v1.9.0` → `v1.9.1` (correção compatível).

## Segurança

O valor lido é validado por `sed` com `[A-Za-z0-9][A-Za-z0-9_.-]*` antes de ser escrito; nada do `promote.yml`
é avaliado em shell. O modo do ficheiro de ambiente mantém-se (reescrita com `cat >`).

## Validações

- `promote-project.spec.ts` (5 testes): reescrita, aspas/comentário, casos sem alteração (valor igual, sem
  PROJECT, sem project, project aninhado, stack adotada, sem promote.yml), valor inválido ignorado e pista
  segura dentro de aspas duplas.
- `node --test src/modules/stacks/*.spec.ts`: 252/252. `tsc --noEmit`: sem erros novos (erros pré-existentes em
  ficheiros `.spec.ts` não relacionados).
- Sem deploy real: confirmar no próximo redeploy da `flowdocs-dev`.
