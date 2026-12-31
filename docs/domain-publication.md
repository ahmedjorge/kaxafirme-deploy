# Integrações e publicação de domínios

Em **Definições → Integrações**, a lista reúne contas Git/Docker Hub, Portainer e
Bindnet. **Adicionar integração** abre o formulário; cada ligação pode ser testada
e removida. Os segredos são cifrados no banco.

Em **Domínios**, o seletor de servidor distingue o Docker local e os servidores
remotos. Num servidor remoto, o agente v2 gere o nginx `kaxafirme-nginx`.

Para publicar neste computador, basta que o Bindnet esteja emparelhado com o servidor
Local ou que o seu nginx esteja a correr na `wnet`, em qualquer ambiente da instalação
(produção, teste ou desenvolvimento). Abra **Domínios → Local → Publicar domínio**,
escolha um container ligado à `wnet` com uma porta TCP exposta, indique um nome da zona
DNS local e selecione **Bindnet SSL** ou **Sem SSL**. Os dispositivos clientes devem usar
o DNS do Bindnet e confiar na sua CA para HTTPS.

O KaxaFirme encontra o nginx do Bindnet na rede `wnet` pelo serviço Compose `nginx` do
projeto `bindnet` (`KXF_BINDNET_PROJECT` muda o nome do projeto); instalações antigas do
Bindnet com o serviço `nginx-ui` continuam a ser reconhecidas. Escreve os sites em
`/etc/nginx/sites-available`, ativa-os com ligações simbólicas relativas em
`sites-enabled`, guarda os certificados em `/etc/nginx/ssl/<nome>/server.crt|key`, valida
a configuração (`nginx -t`) e recarrega esse nginx. A lista inclui também os sites já
existentes e permite ativá-los e desativá-los. As publicações criadas aqui podem ser
editadas e removidas. **Abrir Nginx UI** só aparece quando existe o endereço de uma
integração Nginx UI anterior.

Com um Bindnet que anuncia a capacidade `sites` em `/api/integrations/v1/status`
(API v2), o KaxaFirme deixa de escrever no nginx do Bindnet. Envia a publicação a
`PUT /api/integrations/v1/sites/<id>` e o Bindnet faz o resto:

- gera o site `kxf-<id>`;
- emite e renova o certificado;
- regista o site;
- adota o ficheiro que uma versão anterior tenha escrito.

Remover a publicação chama `DELETE`, que apaga também o certificado. Com um Bindnet
antigo continua o caminho por `docker exec`. Nesse caminho, cada alteração apaga as
pastas `ssl/kxf-<impressão digital>` que nenhum site referencia.

A verificação de DNS da publicação local pergunta ao Bindnet (`dns-check`) se cada
domínio está numa zona local. Fora delas, o domínio precisa de DNS público a apontar
para este computador.

Apagar uma stack **com** os serviços (`down`) remove também as suas publicações: as
ligadas à stack e as de qualquer container seu. Sem `down`, os containers continuam a
correr e as publicações ficam.

### Emparelhamento automático com o Bindnet

O Bindnet identifica o KaxaFirme na sua lista de aplicações pelas etiquetas do serviço
`frontend` (`io.bindnet.app: kaxafirme`, `io.bindnet.app.port: "80"`,
`io.bindnet.app.pair: /api/integrations/bindnet/auto-pair`,
`io.bindnet.app.subdomain: kaxafirme`) e pede o emparelhamento pela rede Docker interna,
através do nginx do frontend (`http://<container-frontend>:80/api/integrations/bindnet/auto-pair`):

```json
{ "url": "https://admin.bindnet.local.com", "token": "bnet_…", "caPem": "-----BEGIN CERTIFICATE-----…", "domain": "kaxafirme.local.com" }
```

O pedido não usa sessão. O KaxaFirme:

1. recusa-o (403) com `KXF_BINDNET_AUTOPAIR=false` (por omissão está ativo);
2. recusa-o (403) se o par TCP ou qualquer endereço de `X-Forwarded-For` não for privado
   ou de loopback, o que exclui pedidos públicos que cheguem pelo endereço publicado;
3. valida o token (`bnet_` + pelo menos 20 caracteres), o URL HTTPS e a CA (X.509 CA
   válida) (400);
4. chama `GET <url>/api/integrations/v1/status` com o token e a CA, e só continua se a
   resposta for 200 com `service: "bindnet"` (502 caso contrário);
5. devolve 409 se já existir uma integração Bindnet noutro endereço cujo token ainda é
   aceite; no mesmo endereço substitui o token (rotação);
6. guarda o URL, a CA e o token cifrado na integração do servidor Local e responde
   `{ "paired": true }`. O pedido fica no registo de auditoria.

O `domain` anunciado é registado no log do backend. O browser usa a API na mesma origem
(`https://kaxafirme.local.com/api`), por isso o CORS do backend não o bloqueia; o
realtime (Centrifugo) verifica a origem, por isso `FRONTEND_URL` (e
`CENTRIFUGO_CLIENT_ALLOWED_ORIGINS`) deve conter `https://kaxafirme.local.com`. É o valor
por omissão do Compose; uma instalação com `.env` próprio tem de o definir.

### Sem portas publicadas

Os ficheiros Compose do KaxaFirme não publicam portas no host. A instalação local é
acedida apenas pelo nginx do Bindnet, em `https://kaxafirme.local.com`. Em
desenvolvimento, o servidor Vite corre na porta interna 80 do container `frontend` e
aceita os nomes `kaxafirme.local.com`, `*.kaxafirme.wnet` e os de
`KXF_DEV_ALLOWED_HOSTS` (por omissão `kaxafirme-frontend-1,frontend`, os nomes pelos quais o
Bindnet chama o container).

## Publicação

Na listagem de containers em Recursos e nos detalhes da stack, **Publicar domínios**
fica no menu de ações/contexto do serviço e está disponível para containers com porta
TCP exposta e ligação à `wnet`. No servidor remoto, requer o agente v2 e o nginx
gerido instalado. O backend confirma novamente o alias e a porta no Docker.

1. **Domínios permitidos**: um ou mais nomes públicos (validados). Só esses nomes
   chegam ao serviço (`server_name`). **Verificar domínios** (também automático ao escrever) mostra, por domínio, se aponta
   para este servidor, para outro, ou se não tem registo (comparado com os endereços
   do servidor e os endereços públicos das definições de certificados). Um domínio
   já servido por outro site do nginx, ou por outra publicação, só é aceite com a
   substituição confirmada (ver [Domínios já em uso](#domínios-já-em-uso)).
2. **Segurança**: Sem SSL, Let's Encrypt (ACME HTTP-01, renovação automática pelo
   agente) ou Autoassinado; HTTPS pode redirecionar HTTP com 308.
3. **Zonas de acesso**: por omissão o site novo recebe as zonas por omissão do
   servidor (por exemplo a CPLP, definidas na página Domínios). Pode abrir a todos os
   países ou escolher países/zonas globais. Numa edição, "Manter as zonas atuais"
   não lhes toca.

O site é o ficheiro `sites-available/<nome>` com a primeira linha
`# kaxafirme-publication:<id>`. O proxy usa `resolver 127.0.0.11` e uma variável
(`$upstream_<alias>_<porta>`, o padrão da reparação): um container parado só faz
este site responder 502; o nginx continua a arrancar e a recarregar. O servidor da
porta 80 inclui `snippets/acme.conf`.

Passos (assíncronos, com progresso nas operações): verificar o nginx; escrever o site
(o agente testa com `nginx -t` e repõe a versão anterior se falhar); ativar; para
Let's Encrypt, emitir o certificado depois de o site responder na porta 80 e
reescrever com o servidor HTTPS. Um certificado válido (mais de 14 dias) que já
cubra todos os domínios é reutilizado e importado para renovação automática. Se algo
falhar, o site volta ao estado anterior (ou é removido, se era novo) e a publicação
fica falhada, com a causa e a saída do nginx; pode ser retomada. Sites externos com o
mesmo nome nunca são sobrescritos.

Editar uma publicação reescreve o site com os novos domínios e emite o certificado
para os novos nomes; as zonas existentes do site mantêm-se. Remover desativa e apaga
o site; os certificados ficam na página Domínios.

### Domínios já em uso

A verificação diz, por domínio, se está livre e quem o usa. No servidor Local pergunta ao
Bindnet (`POST /api/integrations/v1/sites/availability`, capacidade `site-replace`); num
servidor remoto lê o nginx gerido. Só contam sites ativos com o nome exato: um curinga que
o cubra é informação, porque o nginx prefere o nome exato.

Para substituir, o utilizador confirma os sites ou publicações mostrados e o pedido leva
`replace: { sites: [nomes], publications: [ids] }`. O servidor volta a verificar e responde
409 se houver um conflito que não foi confirmado. Depois:

- o site anterior é desativado, com todos os seus domínios, e o ficheiro fica guardado;
- se a publicação falhar, é reativado;
- uma publicação do KXF substituída fica no estado `replaced` e pode ser retomada;
- remover a nova publicação não reativa o site anterior: ative-o na página Domínios.

Não podem ser substituídos: sites gerados pelo Bindnet, aplicações integradas por ele,
ficheiros de `conf.d`, nomes do painel do Bindnet, sites de outra integração e publicações
em curso. Com um Bindnet sem `site-replace`, é preciso atualizá-lo primeiro.

### Publicações anteriores (Nginx UI)

Quando o Nginx UI usava o mesmo `/etc/nginx` do nginx gerido (volume `nginx-etc`), os
sites das publicações estão em `sites-available/<nome>` com a mesma linha de
identificação, por isso continuam visíveis, editáveis e removíveis. Os certificados emitidos pelo Nginx UI são reutilizados e
importados quando a publicação é editada. Na aba Domínios da stack, os sites proxy do
nginx sem publicação cujo destino é um alias/porta de um container da stack aparecem
em "Sites existentes"; **Associar** cria a publicação e só acrescenta a linha de
identificação ao ficheiro.

### Instalação e migração guiadas

Quando o servidor ainda não tem o nginx gerido, a página **Domínios** executa um
preflight somente de leitura. Se as portas 80/443 estiverem livres, **Iniciar nginx**
cria volumes dedicados, prepara `nginx:1.27-alpine` e arranca `kaxafirme-nginx`.
Não pára containers existentes. Se outro proxy publicar as portas, o botão fica
bloqueado até o conflito ser resolvido.

Se detetar um Nginx UI conhecido (`nginx-ui` ou `cpanel-domains`), a página apresenta
**Migrar e iniciar** apenas quando consegue reutilizar os volumes Docker de
`/etc/nginx`, certificados e webroot, as portas estão no formato esperado e a
configuração não é partilhada por outro container. O plano mostra a origem e os
volumes antes de pedir a confirmação escrita. Configurações em bind mounts, rede
host, portas personalizadas, vários candidatos ou volumes partilhados exigem uma
revisão manual e ficam bloqueadas.

A confirmação volta a validar o plano. O agente inicia um container temporário com a
imagem, o entrypoint, o comando real e as redes do nginx gerido, usando os volumes
reconhecidos em modo só de leitura enquanto o Nginx UI continua ativo. O candidato não
publica portas no host: espera-se que o nginx permaneça ativo e depois executa-se
`nginx -t`. Assim, falhas de arranque — incluindo um upstream Docker que não resolve —
são detetadas antes da troca. Só depois o agente para e renomeia o container antigo,
cria um arquivo `.tar.gz` consistente (até 1 GiB) no armazenamento persistente do
agente, com permissões só para o agente, e inicia o nginx gerido. A página acompanha
as etapas no painel de operações. Se a inicialização ou validação falhar, o agente
recolhe os logs do novo container antes de o remover e mostra a saída técnica junto da
causa; isso permite identificar configurações incompatíveis sem perder o diagnóstico. O limite
de retenção é de quatro GiB ou dez arquivos; o KaxaFirme nunca apaga esses backups.
Se a criação ou a validação falhar, tenta parar o novo container, restaurar o nome
original e voltar a iniciar o serviço antigo. O container antigo não é apagado após
uma migração bem-sucedida e fica com o reinício automático desativado. Assim não
volta a ocupar as portas 80/443 quando o Docker reinicia. O ID do backup e o nome
retido aparecem na confirmação. Se houver reversão automática, o agente repõe a
política de reinício original.

Para rollback manual, pare `kaxafirme-nginx`, renomeie o container antigo retido para
o nome original mostrado no Docker e inicie-o. Não apague os volumes: os dois
containers usam a configuração migrada partilhada. O arquivo integral está em
`/data/nginx-migrations` dentro do agente remoto. Se o preflight bloquear uma migração,
resolva o motivo apresentado e atualize a página para gerar um plano novo.

Na linha de comandos, `kxf domains` publica as stacks deste computador: ver [kxf-domains.md](kxf-domains.md).

## API KaxaFirme

- GET `/domains/:serverId/setup` (preflight); POST the same path `{ planId, confirmation }` (só `servers.manage`)
- GET `/edge-integrations`; POST `/edge-integrations/:serverId` (só Bindnet)
- POST `/edge-integrations/:serverId/:type/test`; DELETE `/edge-integrations/:serverId/:type`
- GET/PATCH `/application-environment` (informativo; já não condiciona o Bindnet)
- POST `/integrations/bindnet/auto-pair` (sem sessão; só a partir da rede privada, ver acima)
- GET `/resources/containers/:serverId/:container/publication-target`
- GET `/domain-publications/:serverId?container=...`
- POST `/domain-publications/:serverId/:container` (`zones` opcional: lista de países; `[]` abre a todos)
- POST e PATCH de publicações, `/retry` e `/auto-publish` aceitam `replace: { sites, publications }`
- PATCH `/domain-publications/:id`; POST `/domain-publications/:id/retry`; DELETE `/domain-publications/:id`
- POST `/domain-publications/:serverId/dns` `{ domains, publicationId? }`: DNS, `available`, `verified` e `usage` (com `conflict` `replace`|`blocked` e `reason`)
- GET `/domain-publications/:serverId/detected`; POST `/domain-publications/:serverId/adopt` `{ name, container }`

Leitura exige `servers.view`, publicação exige `servers.manage` e configuração
exige `settings.manage`, sempre com acesso ao servidor associado. A exceção é o
emparelhamento automático, autenticado pelo token Bindnet verificado no próprio Bindnet.

## Tokens de API do KaxaFirme

**Definições → Tokens de API** permite emitir um token com nome, permissões e
validade de 1 a 365 dias, consultar último uso e revogar. O valor completo só é
mostrado na emissão; guarda-se apenas o hash SHA-256. Use `Authorization: Bearer
kxf_...`. GET/POST `/api-tokens` e DELETE `/api-tokens/:id` exigem sessão interativa
e `settings.manage`. Cada utilizador gere os próprios tokens. Tokens nunca podem
emitir outros tokens. O escopo é intersectado com as permissões atuais do titular;
revogação, expiração e estado da conta são verificados em cada pedido. Endpoints
restritos exclusivamente a papéis administrativos exigem sessão interativa.

## Instalação

Aplicar as migrations Prisma do backend KaxaFirme antes de usar a funcionalidade:
`npm run prisma:deploy` com o DATABASE_URL da instalação. Depois atualizar backend
e frontend dos dois produtos. No Bindnet, aplicar também a migration `integration_tokens`; ela preserva a chave única anterior como token legado.

## Deteção de segredos em commits

Os formatos completos são `bnet_[A-Za-z0-9_-]{43}` e `kxf_[A-Za-z0-9_-]{43}`.
Os repositórios incluem `.gitleaks.toml` e o hook `.githooks/pre-commit`, que
inspeciona os blobs preparados no índice e bloqueia tokens completos sem os
imprimir. O hook está habilitado nestes checkouts; num clone novo, execute
`git config core.hooksPath .githooks` (incluindo cada submódulo).
`python3 .githooks/check-secrets.py --all` verifica todo o índice.

Git não reconhece segredos por si. Para proteção de push no GitHub, configurar
os mesmos padrões em Secret Scanning/Custom Patterns, conforme a disponibilidade
na conta. Os prefixos não fazem parte automaticamente do catálogo de fornecedores.

## Confiança HTTPS das APIs

A integração Bindnet aceita um certificado público CA em PEM.
É guardado por integração e usado apenas nas ligações HTTPS dessa API. A verificação TLS não é desativada. Para o Bindnet, o certificado
público pode ser obtido em `/api/mesh/ca`. Um erro de confiança HTTPS exige
configurar a CA correta; não se deve inserir a chave privada neste campo.
