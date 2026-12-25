# Project contribution rules — KaxaFirme (KXF)

## Codename

- The product is **KaxaFirme**; its codename (short code) is **kxf** — written `KXF` in prose and in environment variables, `kxf` in identifiers.
- Use the codename wherever a short name applies: new environment variables (`KXF_*`), identifier and resource prefixes (`kxf-*`), table or namespace prefixes, labels, log tags, branch names (`kxf/<topic>`), User-Agent strings and internal documentation ("a KXF installation", "between KXF instances").
- User-facing copy keeps the product name **KaxaFirme**. Introduce it once as "KaxaFirme (KXF)" in a document, then use KXF.
- Existing `kaxafirme-*` and `KAXAFIRME_*` identifiers (containers, volumes, labels, images, repositories, environment variables, storage keys) are compatibility identifiers: do not rename them without a migration that keeps installed servers and agents working. New ones use the codename.

## Localization

- Implement every new user-facing feature in Portuguese (pt-PT) and English (en-US) in the same change.
- Add each new UI label, hint, notification, validation/error message, and API message to both `services/app/src/lib/i18n/pt-PT.ts` and `services/app/src/lib/i18n/en-US.ts`. Keep identical keys and provide the correct text for each locale; identical values are acceptable for product names and language-neutral terms.
- Do not rely on the runtime's untranslated-text fallback for user-facing copy.
- Before finishing a change that adds or edits user-facing text, run `make check-i18n` from the repository root. The build and development commands also run the changed-source check.
- Read [docs/i18n.md](docs/i18n.md) for the catalog format and full-audit command.

## Templates de ambientes

Ao alterar diretivas de `.env.template`, aplicar [docs/env-templates.md](docs/env-templates.md).
Atualizar os guias PT/EN descarregáveis, o engine, o formulário e os testes na mesma entrega.

### `@network:subnet` (v1.9.0)

`CHAVE=!@network:subnet:REDE` é resolvida **no servidor, no deploy** (`services/server/src/modules/stacks/network-subnet.ts`,
chamada pelos dois scripts de deploy de `stacks.service.ts` logo a seguir a gravar o ficheiro de ambiente), não no browser. No
browser o valor é a própria diretiva (`kind: 'network'`, `resolve-basic.ts`), só de leitura e sem `@validate` aplicado ao texto. Ao
alterar a diretiva, manter o parser, o resolver, o formulário, o script, os dois guias, o README e os testes
(`network.test.ts`, `network-subnet.spec.ts`) alinhados, e propagar a mudança às normas dos projetos que a usam
(`SoT/engineering/environment-templates.md` em FlowCore, FlowDocs e FlowKey). Em templates: usar sempre a forma com `!` e a rede
**privada da stack**, nunca `wnet`/`dbnet` nem redes `external`.

## Publicação (publish.template)

O domínio público (`server_name`) **nunca** é exigido ao projeto: o `publish.template` não declara `domains` (se
declarar, é só sugestão) e o `.env.template` não define variáveis de domínio para ele. Quem publica escolhe os
domínios na interface do KXF, no momento da publicação. O projeto pode declarar `subdomain`, a etiqueta da
publicação no domínio base escolhido (`admin` → `admin.<domínio base>`).

O próprio KaxaFirme declara a sua publicação em `publish.template` (raiz), segundo a norma
`services/app/public/docs/publish-template.*.md`. Um caminho novo de WebSocket, SSE ou upload no nginx de
`services/app` atualiza o template na mesma entrega. Cada publicação declara `health` (rota e método de
verificação pelo gateway público, secção «Saúde» da norma): mudar a rota de saúde da API ou do frontend atualiza-o
também. Ao mudar o parser ou os perfis
(`services/server/src/modules/domain-publications/publish-template.ts`, `publication-routes.ts`,
`publication-health.ts`, `services/server/src/modules/domains/site-probe.ts`), atualizar os
dois guias e propagar a mudança aos templates e ao `SoT/engineering/publication.md` (ou `SoT/PUBLICATION.md`) dos
projetos que a usam: FlowCore, FlowDocs, FlowKey e DRCAE.
