# Diretiva @immutable no engine de templates

Versão: v1.3.0 → v1.4.0 (funcionalidade compatível).

## Implementação

- `services/app/src/lib/env-template/rules/parse.ts`: `# @immutable CHAVE`, sem argumentos, uma vez
  por variável e apenas em chaves declaradas; recusada em variáveis com valor forçado (`!`).
- `EnvTemplateImmutable.tsx` e `StackDialog.tsx`: a variável com valor aparece fechada e marcada
  **Imutável**; o operador abre-a com o ícone de alterar ou, nos segredos gerados (exceto `vapid`),
  gera novo valor; ao abrir surge o aviso de que só deve ser alterada em situações que o
  justifiquem. Sem valor, fica aberta. `EnvTemplateSelect` aceita `disabled`.
- Guias PT/EN, `docs/env-templates.md`, catálogos i18n e `.env.template` do Kaxafirme (`PROJECT`,
  `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB`, `MINIO_BUCKET`, `ENCRYPTION_KEY`).
- Templates e normas do FlowCore, FlowDocs, FlowKey e DRCAE atualizados nos respetivos repositórios.

A resolução não muda: um valor existente já era preservado. Sem alterações no backend, no schema
ou na autorização de stacks por causa da diretiva.

## Validação

Ver a resposta da entrega para os resultados de testes, lint, typecheck, i18n e build.

## Limites

A marca orienta o operador no formulário; não impede a alteração pela API, pelo modo avançado
depois de **Editar sem o template**, nem fora do Kaxafirme. O estado aberto/fechado não é guardado.
Gerar novo valor não cobre `@keypair` nem `@secret:vapid`, cujas metades têm de mudar em conjunto.
