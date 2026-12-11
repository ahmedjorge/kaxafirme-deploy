# Project contribution rules

## Localization

- Implement every new user-facing feature in Portuguese (pt-PT) and English (en-US) in the same change.
- Add each new UI label, hint, notification, validation/error message, and API message to both `services/app/src/lib/i18n/pt-PT.ts` and `services/app/src/lib/i18n/en-US.ts`. Keep identical keys and provide the correct text for each locale; identical values are acceptable for product names and language-neutral terms.
- Do not rely on the runtime's untranslated-text fallback for user-facing copy.
- Before finishing a change that adds or edits user-facing text, run `make check-i18n` from the repository root. The build and development commands also run the changed-source check.
- Read [docs/i18n.md](docs/i18n.md) for the catalog format and full-audit command.

## Templates de ambientes

Ao alterar diretivas de `.env.template`, aplicar [docs/env-templates.md](docs/env-templates.md).
Atualizar os guias PT/EN descarregáveis, o engine, o formulário e os testes na mesma entrega.
