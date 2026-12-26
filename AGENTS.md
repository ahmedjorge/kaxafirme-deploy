# Project contribution rules — KaxaFirme (KXF)

## Segurança e dados sensíveis (obrigatório)

Norma do projeto, a cumprir à risca por qualquer agente de IA e por qualquer pessoa, em **todas** as alterações. Prevalece
sobre rapidez e comodidade. Na dúvida, não publicar, não gravar e perguntar.

**Dados sensíveis** são passwords, tokens, chaves privadas, certificados com chave, cookies, URLs de ligação com
credenciais, ficheiros `.env*` preenchidos, `config.json` do Docker, dumps e backups, dados pessoais e de clientes, e
endereços ou nomes internos que ajudem um ataque.

1. **Pensar na segurança antes de escrever.** Em cada alteração, ver quem pode chamar o código, com que permissões, que
   dados entram e saem, e o que acontece se falhar. Aplicar o menor privilégio e validar no servidor.
2. **Nada sensível no Git**: nem em código, testes, exemplos, documentação, changelog, mensagens de commit, nomes de branch
   ou pull requests. Usar valores claramente fictícios (`example.invalid`). O `.env.template` só leva diretivas e valores
   que não sejam segredos.
3. **Antes de cada commit**, rever o diff completo e os ficheiros novos, e correr `python3 .githooks/check-secrets.py`.
   Não usar `git add -A` sem ver a lista, nem saltar os hooks com `--no-verify`.
4. **Nada sensível em saídas**: logs, mensagens de erro, respostas da API, eventos em tempo real, auditoria, relatórios,
   capturas de ecrã ou conversas com o agente. Ao inspecionar um ambiente, mostrar nomes de variáveis, nunca valores.
5. **Nada sensível em argumentos de processos, URLs ou nomes de ficheiros**: usar stdin, variáveis de ambiente do processo ou
   ficheiros temporários `0600`, apagados no fim.
6. **Segredos guardados** ficam cifrados (ou só o hash, se bastar comparar), não são devolvidos pela API e não chegam ao
   browser. Tokens temporários têm validade curta, âmbito mínimo e são revogados no fim.
7. **Nada para fora sem autorização**: não enviar código, dados ou identificação do utilizador ou do projeto para serviços
   externos (pastebins, conversores, APIs, artefactos públicos).
8. **Sem atalhos inseguros**: não desligar TLS, autenticação, validações ou o isolamento de containers; não expor portas
   nem o socket do Docker além do que a funcionalidade exige.
9. **Se um segredo for exposto**, parar e avisar logo o utilizador, sem repetir o valor. Apagá-lo do ficheiro não chega:
   tem de ser trocado. Só reescrever o histórico com autorização.
10. **No fim**, dizer o que a alteração muda em segurança e o que ficou por verificar.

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
