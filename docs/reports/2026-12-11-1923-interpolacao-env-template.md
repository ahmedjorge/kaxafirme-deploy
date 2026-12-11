# Diretiva @interpolate no engine de templates

Versão: v1.2.0 → v1.3.0 (funcionalidade compatível).

## Implementação

- `services/app/src/lib/env-template/interpolate.ts`: parsing de `{{CHAVE}}` e `{{CHAVE|urlencode}}`
  (1 a 32 marcadores, 4096 caracteres) e cálculo do valor, vazio enquanto uma origem estiver vazia.
- `rules/dependencies.ts`: as origens entram no grafo de dependências (ciclos, autorreferência,
  chaves inexistentes e cadeias acima de 100 recusados).
- `resolve.ts` e `rules/values.ts`: valor existente preservado, vazio recalculado, `!` força;
  `changeTemplateValue` propaga uma edição às interpolações que ainda seguem as origens;
  `secretTemplateKey` herda a ocultação de qualquer origem.
- `rules/form.ts`: uma variável derivada vazia cuja origem já está a ser pedida não é pedida.
- `StackDialog.tsx` e `EnvTemplateInterpolation.tsx`: nota de origem e **Repor valor calculado**.
- Guias PT/EN, `docs/env-templates.md`, README, catálogos i18n e `.env.template` do Kaxafirme
  (`CENTRIFUGO_CLIENT_ALLOWED_ORIGINS` segue `FRONTEND_URL`).

O estado «automático/manual» não é guardado: decide-se por comparação com o valor calculado.
Sem alterações no backend, no schema ou na autorização de stacks; o conteúdo do template
continua a não ser executado.

## Validação

Ver a resposta da entrega para os resultados de testes, lint, typecheck, i18n e build.

## Limites

Um valor interpolado guardado não é atualizado sozinho quando uma origem muda fora do
formulário. Itens repetidos numa lista interpolada não são removidos.
