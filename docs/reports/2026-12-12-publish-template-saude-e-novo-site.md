# publish.template: rota de saúde e «Novo site» em três modalidades

## Contexto

Uma publicação só dizia ao KXF **para onde** ir e **que perfil** tinha cada caminho; o estado do site vinha de
um pedido à página inicial. Isso não distingue «o proxy responde» de «a aplicação está saudável» (um gateway
devolve 200 com a base de dados em baixo). Além disso, o «Novo site» só publicava um site avulso ou uma stack com
template, com um seletor de stacks simples.

## Entrega

- `publication-health.ts`: `health` por publicação (`path`, `method` GET|HEAD, `expect`, `contains`, `timeout`),
  forma curta (`health: /api/health`), validação estrita e `statusAccepted`. Guardado em `nginxOptions.health`
  (JSON existente: sem migração). `publish-template.ts` aceita-o; `publication-config.ts` valida-o e não altera o nginx.
- `site-probe.ts`: depois de a página inicial responder, pede a rota de saúde na origem final (sem seguir
  redirecionamentos, DNS validado como público, mesma verificação de TLS). Falha de `health` com a página a
  responder: site **instável** (`error: health`) e `health` com método, estado e motivo. Site offline: não é pedida.
- `DomainsService.checkSites` lê a saúde declarada das publicações; a cache inclui a rota (mudá-la volta a verificar).
- Galeria de sites: chip «Saúde GET /api/health · 200» (verde/vermelho) e motivo no estado.
- Novo site: modalidades **Aberto**, **Serviço** (containers da `wnet` com porta TCP, lista pesquisável com
  estado, imagem, portas e sites servidos; alias, porta, domínios, HTTPS, saúde opcional) e **Template** (só stacks
  com `publish.template`). `PublishTemplateIndex` + `GET …/template-stacks` leem os repositórios com concorrência 3,
  guardam 10 min (30 s as falhas) e respondem com o que já têm e `pending`.
- Templates e normas: KXF, FlowCore, FlowDocs, FlowKey, DRCAE (rotas escolhidas a partir dos gateways de cada
  projeto); guias PT/EN (secção «Saúde», modalidades), `AGENTS.md` e os `SoT` dos projetos.

## Validações

- Servidor: 727 testes passam (732 no total), `tsc` sem erros fora dos `*.spec.ts`; novos: `publication-health.spec.ts`,
  `site-probe.spec.ts` (pedido real com HEAD/GET e corpo JSON), `domains-overview.spec.ts`, `publish-template-index.spec.ts`.
- App: `tsc` limpo; `NewSiteDialog.test.tsx` (3 modalidades, pesquisa, publicação de um serviço, só stacks com template),
  `service-targets.test.ts`; `make check-i18n` válido.
- Os cinco `publish.template` reais foram lidos pelo parser (`health` resolvido em todas as publicações).

## Limites

- As rotas de saúde dos projetos foram escolhidas a partir do código dos gateways e backends; não foram pedidas a
  servidores reais. FlowKey (site) usa a página inicial e DRCAE (app) usa `/__gateway_health`, que só prova o gateway.
- `health` não é ainda editável na interface das publicações já criadas (edita-se pelo template ou pela API); a
  modalidade Serviço aceita só o caminho (GET, 2xx).
- Um repositório de stack que falha ao ler fica oculto na modalidade Template (a mensagem conta-os).
