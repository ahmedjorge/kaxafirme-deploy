# publish.template: publicações declaradas pelos projetos

## Contexto

O stream SSE do FlowKey (`/api/licenses/events`) não chegava aos consumidores por HTTPS: o site
`flowkey.dev.brainsoftstp.com` (mantido à mão, fora das publicações) tinha buffering e, com TLS, o nginx retinha a
resposta até 16 KiB. As publicações do KXF só sabiam gerar um `location /` com opções globais.

## Entrega

- `publication-routes.ts`: rotas por publicação (caminho, `prefix`/`exact`, perfil, destino próprio, timeouts,
  tamanho do corpo, diretivas validadas) e geração de um `location` por rota com as diretivas do perfil.
- `publication-config.ts`: `nginxOptions.routes` validado e usado na geração; sem rotas, o site não muda.
- `publish-template.ts`: parser YAML v1 (sem aliases YAML, 64 KiB, 20 publicações, 50 rotas), `{{VAR}}` a partir do
  ambiente, validação completa, erros e variáveis em falta devolvidos sem exceções.
- `POST /api/domain-publications/template/preview` (permissão de gestão de servidores).
- Norma `publish-template.pt-PT.md` / `.en-US.md`, publicada na página Documentação; catálogos i18n.
- Templates nos projetos: FlowKey (2 publicações para o gateway, SSE exato e WebSocket) e FlowDocs (gateway,
  `/api/` upload, `/assets/` estático).

## Validações

- `node --import tsx --test src/modules/domain-publications/*.spec.ts`: 28 testes, 0 falhas (7 novos).
- `nginx -t` (nginx 1.27) sobre o site gerado a partir do template de exemplo (SSE, WebSocket para outro serviço,
  estático, duas publicações, TLS).
- `make check-i18n`; eslint nos ficheiros do módulo (sem erros; os avisos `no-floating-promises` dos `it()` são os
  mesmos dos testes existentes); `tsc` da app sem erros. O `tsc` do servidor mantém os 20 erros anteriores, todos
  em testes de outros módulos.
- Reprodução do problema SSE: nginx TLS → nginx → servidor SSE: 0 eventos com buffering, entrega imediata sem.

## Limites e próximos passos

- A interface ainda não importa o template: falta «Carregar publish.template» no assistente de stack e em Publicar
  domínios, e criar/atualizar as publicações a partir dele (o motor e a pré-visualização já existem).
- Domínios curinga (`*.dominio`) continuam fora das publicações; o FlowDocs SaaS precisa deles para subdomínios
  de tenants.
- Sites mantidos à mão (ex.: `flowkey.dev.brainsoftstp.com`) ainda não são sinalizados como divergentes do template.
- As mensagens de erro do parser do template (devolvidas em `errors`) estão só em português.
