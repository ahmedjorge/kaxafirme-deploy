# Changelog

## Unreleased
### Chat 74b5f409-acfa-4550-bf09-dcffdd45ff0a (2026-12-12)

- **publish.template** (norma nova, PT/EN em Documentação): cada projeto declara em YAML as suas publicações — várias por template, cada uma com domínios (via `{{VAR}}` do ambiente), TLS, zonas e o destino (alias e porta na wnet). As rotas geram um `location` cada, podem ir para outro serviço e têm um perfil: `http`, `sse` (sem buffer nem gzip — por HTTPS o nginx retinha os eventos até 16 KiB), `websocket`, `static` e `upload`. Pré-visualização sem tocar em servidores: `POST /api/domain-publications/template/preview`. As publicações guardam as rotas em `nginxOptions.routes` (sem migração); sem rotas, o site é o de sempre.
- `publish.template` do próprio KaxaFirme (frontend como entrada: `/api/` em upload até 10 GiB, `/connection/` WebSocket, `/emulation` SSE) e nova variável `KXF_PUBLIC_DOMAINS`; o nginx do frontend passa `X-Accel-Buffering`. Regra em `AGENTS.md`; templates também em FlowCore, FlowDocs, FlowKey e DRCAE.
- Domínios › **Novo site**: além do site avulso, modo **Stack (publish.template)** — escolhe-se uma stack Git do servidor e o KXF lê o `publish.template` do repositório, resolve as variáveis no servidor (sem as enviar ao browser), associa cada publicação ao container da stack com o alias e a porta, mostra rotas, conflitos e a configuração nginx, e publica as escolhidas pelo fluxo normal (`nginx -t`, certificado, zonas, operações). API: `GET /api/domain-publications/:serverId/stack/:stackId/template`.

### Chat 452f4962-bc46-4442-83ba-76dedfd4ccb5 (2026-12-12)

- Remover stack (Down e remover com Down): o pedido responde logo e a remoção termina em segundo plano (progresso e resultado pelo realtime), em vez de depender do tempo do gateway (504 com a remoção a concluir na mesma). Se a stack já não existir, a API devolve 404 claro (a UI retira a linha obsoleta) em vez do erro cru do Prisma; qualquer P2025 passa a ser 404. Os timeouts de leitura/envio por omissão das publicações Nginx passam de 60 s para 3600 s.
- Nova stack: a lista de repositórios da conta Git vem ordenada pelo último push (GitHub `sort=pushed`), com cadeado/globo, descrição, linguagem, estrelas, branch padrão, fork/arquivado e data relativa. O campo **Branch ou tag** lista os branches e tags reais do repositório (branch padrão e protegidos assinalados), com alternância para digitação manual. O deploy aceita tags (update por branch, senão pela tag).
- Publicar domínios › Verificar DNS: além de para onde aponta, diz se o domínio está disponível ou já em uso por outra publicação (deste ou de outro servidor), site Nginx não gerido ou variáveis de ambiente de outras stacks (informativo).
- Domínios: o agente (2.15.0) numera cada alteração à configuração do nginx (diário com revisão; também deteta edições feitas à mão) e expõe `GET /v2/nginx/revision` e `/changes?since=N`. O KXF guarda o que leu (sites e certificados) na base de dados (`NginxSnapshot`) com a revisão em que o leu: enquanto a revisão não muda a página responde sem voltar a ler o agente, e quando muda só relê o que o diário diz que mudou (ficheiros e/ou certificados). A resolução dos upstreams com variáveis é guardada por hash do ficheiro e o DNS fica em cache 5 min. Agentes antigos continuam a funcionar (sem diário).
- Domínios › Sites: listagem compacta numa linha por site (interruptor, domínio principal +N, destino, SSL, DNS, stack, zonas e ações), com filtros por estado (Todos, Ativos, Inativos, Com alertas).
- Domínios › Configuração nginx: explorador de ficheiros de toda a raiz `/etc/nginx` (caminho navegável, acesso rápido, filtro, nova pasta, novo ficheiro, editor com `nginx -t` e reversão). Ficheiros e pastas importantes (`nginx.conf`, `mime.types`, `snippets/acme.conf`, ficheiros `kaxafirme-*`, `@default-https`, pastas base e ligações de ativação) são protegidos: editáveis, nunca apagáveis; chaves privadas nunca são mostradas.
- Domínios › Sites: cada domínio do site aparece como ligação pública clicável (`https://` quando o servidor tem SSL, `http://` caso contrário, com a porta se não for a padrão), que abre num novo separador. Wildcards, expressões regulares e o servidor por omissão não têm ligação.


### Chat fe71d426-ef6a-44a9-84b7-b6cacff8eec7 (2026-12-12)

- Zonas de acesso e Starlink: o backend passa a juntar às redes de cada país os prefixos dos geofeeds RFC 8805 (por omissão o da Starlink, `https://geoip.starlink.com/feeds/csv`, renovado diariamente e guardado em `data/geoip/geofeeds.json`). Um assinante Starlink em Angola, cujo IP a base de registos coloca nos EUA ou no país da estação terrestre, passa a contar como AO; o `geo` do nginx escolhe o prefixo mais específico, por isso o geofeed prevalece. `KXF_GEOFEED_URLS` substitui a lista (`none` desliga). O país mostrado na Segurança usa a mesma regra. É preciso voltar a aplicar as zonas (ou esperar pela próxima gravação) para o agente receber as novas redes.
- Domínios e Segurança carregam da cache do KXF: as listagens dos agentes (ficheiros, certificados, zonas; alertas, estatísticas, regras, bloqueios, exceções, retenções) ficam em memória, são servidas de imediato, renovadas em segundo plano quando passam o TTL (30 s em Domínios, 15 s em Segurança) e mantidas quentes a cada minuto enquanto forem lidas; abrir o menu de servidores pré-aquece cada servidor. Qualquer alteração a um servidor apaga a sua cache. Novo botão **Hidratar** nas duas páginas (`POST /domains/:serverId/hydrate` e `/security/servers/:serverId/hydrate`) consulta o agente na hora e preenche a cache. A cache é por processo (não persiste entre reinícios) e não inclui o conteúdo dos ficheiros em edição nem um alerta aberto por id.
- Suspensão temporária dos filtros de zona (página Domínios › Zonas e firewall): «Suspender zonas» levanta a verificação de todos os sites com zonas ou de um conjunto escolhido, durante 1 hora a 30 dias, com motivo. O agente mantém o `include` e só troca o ficheiro `kxf-zones/<site>.conf` por um sem `return 403`; quando a suspensão expira (sincronização a cada minuto) ou se clica «Retomar filtros agora», a verificação volta. Novos endpoints `POST/DELETE /v2/nginx/zones/suspension` no agente e `/domains/:serverId/zones/suspension` na API; exige atualizar o agente.


### Chat e0340c9c-4444-46cb-9754-98988544e930 (2026-12-12)

- Redeploy de stack: quando falha (por exemplo um serviço one-shot a sair com erro ou um timeout do gateway), o estado de runtime (containers, volumes, portas) é ressincronizado antes de devolver o erro, para o painel não mostrar a stack vazia enquanto existem recursos no servidor.

### Chat 4f34611a-42bc-4afc-ba39-bef495e55bcd (2026-12-12)

- Nova diretiva `CHAVE=!@network:subnet:REDE` (v1.9.0): vale as sub-redes, em CIDR, da rede Compose `REDE` da própria stack. O servidor resolve-a em cada deploy, depois de gravar o ficheiro de ambiente e antes de o Compose o ler, e cria a rede com as etiquetas do Compose quando ainda não existe (o `up` adota-a e a sub-rede mantém-se). No formulário é só de leitura, não aparece em «Por configurar» e não é validada como valor escrito. Guias PT/EN, README, `docs/env-templates.md` e `AGENTS.md` atualizados; testes `network.test.ts` e `network-subnet.spec.ts`.

### Chat a2986ebb-3aac-4c0b-b2ee-8f58c91bdfd1 (2026-12-12)

- Detalhe da stack: novo botão **Ambientes** junto às outras ações. O popup lista as stacks irmãs noutros ambientes (reconhecidas automaticamente pelo mesmo prefixo de nome ou pelo mesmo repositório) e só muda de ambiente ao escolher uma. É possível remover uma relação ou adicionar outra com **Relacionar stack**; as relações manuais ficam guardadas no browser.
- Migração em massa de stacks entre ambientes: botão **Migrar ambiente** na seleção da página Stacks e ação por ambiente em Definições › Ambientes. Só migram as stacks cujo servidor está vinculado ao ambiente de destino; as restantes ficam listadas com o motivo (`POST /stacks/environment/migrate`).
- Ambientes raiz: opções **Mostrar as stacks das ramificações** (a lista de stacks e o Dashboard incluem as dos subambientes) e **Permitir entrar sem stacks** (desligada, o ambiente vazio deixa de aparecer no seletor). Nova migração `environment_root_options`.
- Ambientes: arrastar um ambiente para outro (ou para a faixa da raiz) em Definições move-o entre ramificações; o seletor de ambientes ganhou expandir/recolher por ramificação, **Expandir todos** e **Recolher todos**.
- Nova stack/edição com `.env.template`: secção **Colar bloco de variáveis** no passo das variáveis. Analisa linhas `NOME=valor`, aplica as variáveis do template aos respetivos campos, ignora as geradas pelo template e assinala as desconhecidas com a opção de as aceitar (ficam em «Variáveis fora do template»).


### Chat b9e842e9-38e3-4d17-9c62-291732ca6cf4 (2026-12-12)

- Novo binário **`kxf`** (alias **`kaxf`**), a linha de comandos principal do KaxaFirme para o computador onde corre uma instância local (código em `cli/`, Go): `kxf promote` (corre o `bin/promote` do checkout, encontrado pela pasta atual, por `KXF_HOME` ou por `kxf home set <dir>`), `kxf sign` (o antigo `kxf-sign`, agora em `cli/internal/sign`; `kxf-sign` continua a compilar-se à parte para os scripts), `kxf desk start|stop|restart|status|logs`, `kxf completion bash` e `kxf version`. `tools/kxf-sign` foi movido para `cli/`.
- Novos alvos make: `bin-build[-cli|-desk]` (apaga os binários anteriores e compila), `bin-release[-cli|-desk]` (publica em GitHub releases `kxf-v<versão>` e a do desk; compila antes se faltarem), `bin-publish[-cli|-desk]` (compila e publica sempre), `bin-install[-cli|-desk]` (instala; ignora se a versão atual já está instalada; acrescenta ao `PATH` e ao bash completion), `bin-reinstall[-cli|-desk]`, `bin-uninstall[-cli|-desk]` (pára o serviço e os processos do desk antes de remover) e `bin-clean[-cli|-desk]`. Lógica em `scripts/bin-tool.sh`.
- `kxf promote`: o `bin/promote` foi portado por inteiro para Go (todos os comandos e o `--dockerhub` multi-conta), por isso corre sem Bash em Linux, macOS e Windows. Verificado por testes e por comparação diferencial com o Bash usando um `docker` falso. Correções face ao Bash: `stages` lê só a chave `stages:`, `stages create|remove` preservam o resto do `promote.yml`, `status` itera os stages reais e `stage` com origem posterior ao destino falha com uma só mensagem. `watch` usa eventos nativos com fallback para polling. A política `BUILD_WITH_TEST=true` é imposta em todos os comandos; `--dockerhub *` sem aspas funciona independentemente da ordenação de locale do shell; no Windows o endpoint do Docker usa named pipes. `publish next` regista o `VERSION` no Git (commit só do `VERSION` e push; `--no-git` desliga), igual ao Bash. `bin/promote.ps1` passa a preferir o `kxf promote` quando está instalado (`PROMOTE_FORCE_BASH=1` mantém o Bash). Os builds paralelos do `publish next`/`build` (no `kxf promote` e no `bin/promote`) mostram agora o progresso em tempo real (linhas com prefixo `[serviço]` e um aviso a cada 30 s sem output), em vez de guardar o log até ao fim, e não leem o terminal; a falha ao commitar ou enviar o `VERSION` desfaz o commit e repõe o `VERSION`. O incremento de versão (`build --next`, `publish next`) preserva o número de segmentos: `v8.38.13.1` passa a `v8.38.13.2` (e `--patch` dá `v8.38.14.0`) em vez de perder o 4.º segmento; sem flag incrementa-se o último segmento, e com 3 segmentos nada muda. `make bin-reinstall-cli` volta a recompilar sempre (antes reaproveitava um binário antigo com a mesma versão).
- Os scripts de assinatura do desk usam `kxf sign` quando o `kxf-sign` autónomo não está instalado.


### Chat 2efb07ae-c470-468f-80e8-6315d4fabe65 (2026-12-12)

- Stacks Git e projetos carregados: se o projeto tem `promote.yml`, os seus `stages` passam a ser as opções de `STAGE`, que o operador tem de escolher (o stage atual fica selecionado numa atualização). Evita duas stacks do mesmo projeto no mesmo stage e servidor, que partilham aliases de rede, e o deploy de imagens de outro stage. Guias PT/EN e `docs/env-templates.md` atualizados. Versão `v1.7.0`.
- Atualizar stack: o `.env.template` e os ficheiros lidos por `!@file:` (por exemplo `VERSION`) vinham de um clone temporário reutilizado sem ir buscar os commits novos da branch, por isso o formulário mostrava valores e descrições antigos e parecia ignorar o `!`. O clone reutilizado é agora levado à ponta da branch em cada leitura (`GitPreviewWorkspace`), e «Próximo» volta a fazer Git pull sempre que a caixa Git está marcada, em vez de só na primeira vez. Versão `v1.6.1`.
- Stacks: o servidor guarda o histórico dos valores de cada variável antes de cada atualização (`Stack.envHistoryJson`, até 10 por variável; migração `20261212050000_stack_env_history`). Em `!@interpolate`, o formulário lista esses valores em «Valores anteriores» (mascarados quando são segredo) para repor qualquer um. Teste de `!@interpolate` alinhado com o contrato editável. Guias PT/EN, i18n, README e `docs/env-templates.md` atualizados. Versão `v1.6.0`.


### Chat 118e0501-b90c-48b6-9179-da633e2b3437 (2026-12-12)

- Novo **Cofre** de senhas (`/vault` e separador **Cofre** de cada servidor). O cofre de um servidor fica guardado no próprio servidor pelo agente v2, cifrado de ponta a ponta: o agente e o servidor só veem blocos opacos (AES-256-GCM por entrada; a chave do cofre é embrulhada para a chave X25519 de cada KaxaFirme). Um KaxaFirme aprovado pede acesso e um membro dá-o depois de comparar impressões digitais; quem cria o cofre recebe uma chave de recuperação, mostrada uma única vez. Entradas com nome, utilizador, endereço, senha, notas e etiquetas, versões anteriores, registo de quem abriu cada senha, gerador de senhas, ocultação e limpeza da área de transferência ao fim de 30 segundos. Permissões novas: `vault.view`, `vault.reveal`, `vault.manage`, `vault.export`. Ver `docs/vault.md`.
- **Senhas privadas**: cada pessoa tem um cofre privado que fica só na sua instância do KaxaFirme, cifrado com uma senha-mestra (scrypt) diferente da palavra-passe da conta; nem um administrador o lê. Migração `20261212060000_private_vault`.
- **Exportar e importar senhas** de um ou vários servidores de uma vez (e do cofre privado) num ficheiro `.kxfvault` cifrado com uma senha forte definida na exportação (16+ caracteres, quatro classes), exigida na importação. Na importação escolhe-se o destino de cada origem e o que fazer às entradas que já existem.
- **Banir um KaxaFirme de um servidor** (Acesso → KaxaFirmes neste servidor, ou `agent clients ban|unban` no servidor): o banido deixa de poder usar o agente, não volta com código por email, os pedidos abertos são cortados, perde o acesso ao cofre (a chave é renovada e as senhas que abriu ficam marcadas por trocar), o token do agente é substituído e os emails de aviso são notificados. O banimento não retira chaves SSH: o diálogo avisa para as retirar também.
- Segurança do cofre: operações sensíveis exigem confirmar a palavra-passe da conta (5 minutos); tentativas erradas são limitadas; tokens de API não entram no cofre; respostas com `Cache-Control: no-store`; o registo de auditoria não guarda o corpo dos pedidos do cofre. O servidor não decide quem é membro: cada membro tem uma prova feita com a chave do cofre (um membro forjado aparece como «Não verificado» e fica de fora na renovação seguinte) e cada KaxaFirme recusa um cofre que não descenda do que conhecia (`vault_replaced`).
- Agente 2.14.1: API `/v2/vault`, estado `banned` e rotação do token.
- Stacks — **stage e versão**: a listagem mostra o `STAGE` e a `VERSION` de cada stack (colunas próprias, filtro por stage, incluídos na pesquisa) e a página da stack mostra-os junto ao nome. Nas stacks sem Git (Compose), `STAGE` e `VERSION` são obrigatórios e indicados pelo utilizador na criação, na edição e na duplicação (campos próprios no passo das variáveis, que prevalecem sobre os valores das variáveis); o servidor recusa guardá-las sem eles. As stacks registadas a partir do que já corre num servidor não são bloqueadas.
- Stacks sem `STAGE` ou `VERSION`: **Definir** (na listagem) e **Definir stage e versão** (na página da stack) abrem uma janela que grava só essas variáveis (`PUT /stacks/:id/identity`), sem redeploy nem paragem dos serviços; os valores entram no próximo deploy. O histórico de valores das variáveis e o documento `.env` da stack são atualizados.
- Confirmações de ações destrutivas: a janela muda de cor conforme a gravidade — amarelo (atenção), laranja (interrompe serviços ou remove o que pode ser recriado) e vermelho (os dados perdem-se de vez). Aplica-se à confirmação genérica (gravidade indicada pela ação ou deduzida: contagem decrescente ou rótulo que apaga dados → vermelho; nome a escrever → laranja; resto → amarelo) e ao **Down** de stacks (laranja para «Só os serviços», vermelho para «Serviços e dados»).
- Caixas de confirmação por texto: um ícone de **colar** aparece ao passar o rato no canto inferior esquerdo da caixa (ou ao receber o foco pelo teclado) e cola o conteúdo da área de transferência. Se o navegador recusar o acesso, o ícone fica destacado e sugere Ctrl+V. Disponível na confirmação genérica, no Down de stacks e na conversão de stacks.
- Nova stack — passo **Resumo** redesenhado: cartões para o nome, o servidor (com o ambiente) e o stage/versão; a origem mostra o repositório como `dono/repositório` (URL completa por baixo), a branch e os ficheiros Compose em etiquetas; as variáveis aparecem como etiquetas numa área com scroll, com o total e as secretas assinaladas (valores sempre ocultos). O resumo passa a listar as variáveis que vão de facto ser enviadas (incluindo as do template e STAGE/VERSION).


### Chat 4cd9dae6-7a8e-427f-9fa0-b9dd120415bf (2026-12-12)

- `.env.template`: `!@interpolate` continua a recalcular valores derivados em cada resolução, mas agora deixa o valor editável. Em atualizações de stacks, o formulário permite editar o resultado, repor o calculado ou manter o valor anterior da stack. Guias PT/EN, catálogo i18n e README atualizados. Versão `v1.5.0`.


### Chat d22e5340-d146-48d5-8841-09838b61f1c8 (2026-12-11)

- Stacks — regra de `DOCKERHUB`: quando o `.env.template` não declara a variável ou a deixa sem valor (`DOCKERHUB=` / `DOCKERHUB=@value:`), o deploy, a resolução de recursos externos e a pré-visualização do Compose usam o utilizador da conta Docker Hub selecionada na stack. Antes só a variável ausente era preenchida; uma declaração vazia seguia vazia para o Compose. Um valor indicado pelo template ou pelo operador nunca é substituído.


### Chat 1d4065d1-7636-485b-ba45-82b8d85e83c0 (2026-12-11)

- Nova página **Documentação** (`/documentation`), aberta pelo botão **Documentação** da página inicial (sem entrada no menu lateral) e disponível a qualquer utilizador autenticado: lê os documentos de referência dentro do KaxaFirme, com índice de secções, e descarrega o `.md` no idioma em leitura (português ou inglês, independente do idioma da interface). Começa com as **Normas do .env.template**; novos documentos entram em `services/app/src/lib/docs-library.ts` com os dois ficheiros em `services/app/public/docs/`.
- Ambientes — **Gerar outra cor** devolve uma cor diferente em cada clique: o servidor escolhe ao acaso entre as cores vivas mais distantes das já definidas (antes devolvia sempre a mais distante, quase igual de pedido para pedido) e o formulário envia as cores já mostradas em `GET /api/environments/suggested-color?avoid=` para não as repetir.
- Ambientes — criar ou editar um ambiente exige pelo menos um servidor selecionado quando já existe algum servidor integrado; sem servidores registados o ambiente continua a poder ser guardado. A regra é aplicada no formulário.
- Ambientes — o texto sobre a cor do ambiente passa a ser branco sempre que o contraste chega a 3:1 e escuro apenas em cores claras (amarelo, lima, ciano); o formulário mostra uma pré-visualização do seletor com a cor escolhida.
- Notificações em toast no canto inferior direito, com o tema da aplicação (claro/escuro), ícone e faixa de cor por tipo e botão de fechar. Quando o painel de progresso de operações está nesse canto, os toasts sobem para cima dele; no telemóvel ficam acima da barra de navegação.
- Nova stack a partir de Git: a secção **Ficheiros Compose** só aparece depois do pré-clone. **Ler repositório** (ou **Próximo**) clona o repositório e a branch indicados, lista os ficheiros Compose encontrados e propõe `docker-compose.deploy.yml` quando existe, depois os nomes convencionais; os campos sugerem os ficheiros encontrados e avisam quando um caminho não existe no repositório lido. Mudar de repositório, branch ou conta volta a pedir a leitura. `POST /api/stacks/git-template` devolve também `composeFiles`.
- Ficheiros Compose encontrados no repositório: a lista passa a incluir todos os ficheiros com nome de Compose (`compose*.yml|yaml`, `docker-compose*.yml|yaml`, como `docker-compose.deploy.yml`), mesmo os que só têm `include:`, e qualquer outro YAML com `services:` ou `include:` no topo; os ficheiros da raiz aparecem primeiro e o limite subiu de 30 para 100. Antes só entravam ficheiros com `services:`.
- Formulário do `.env.template`: as variáveis por configurar ficam sempre destacadas e o operador escolhe entre **Por configurar no topo** (inicial) e **Manter nos grupos**, que as deixa no seu grupo e posição. Ao regressar ao grupo, a variável fica marcada como **Configurado** durante alguns segundos. Cada grupo pode ser recolhido ou expandido, com **Recolher todos**/**Expandir todos**, e mostra quantas variáveis tem por configurar.
- **Assinatura de binários**: o KaxaFirme passa a guardar os certificados de assinatura de código no agente de um servidor (raiz própria e um certificado por produto, renovado sozinho) e a assinar os executáveis Windows das compilações. Novo separador **Definições → Assinatura** (servidor das chaves, criar autoridade, produtos, descarregar a raiz `.cer`, tokens por produto), nova permissão `signing.sign`, `POST /api/signing/sign` com registo de cada assinatura nos Logs de auditoria, e cliente `tools/kxf-sign`, que envia apenas o resumo do ficheiro. Agente v2 `2.13.0` (`/v2/signing`); migração `20261211210000_binary_signing`. Ver `docs/binary-signing.md`.
- `desk/scripts/sign-windows.sh` usa o `kxf-sign` quando `KXF_URL` e `KXF_SIGN_TOKEN` estão definidos e grava a raiz KXF em `config/kaxafirme-codesign.cer`, que o instalador já importa; sem essas variáveis assina como antes. `KXF_SIGN_FALLBACK=local` permite recorrer ao certificado local quando o KaxaFirme está inacessível.
- Nova stack: chegar ao último passo com **Próximo** deixava o mesmo clique guardar a stack, porque o botão era reaproveitado como **Guardar stack**. Os dois botões passam a ser elementos distintos e a stack só é guardada em **Guardar stack**.
- Editar uma stack Git volta a respeitar o `.env.template`: ao abrir a edição, o KaxaFirme lê o template do repositório, branch e credenciais da própria stack (`GET /api/stacks/:id/env-template`) e mostra o mesmo formulário da criação, com os valores atuais da stack. As variáveis que a stack já tem e o template não declara ficam em **Variáveis fora do template** e são mantidas; **Editar sem o template** devolve a lista simples. Guardar não fica bloqueado enquanto o template é lido.
- Variáveis de ambiente das stacks (criação e edição): campo **Procurar variável**, que filtra pelo nome, pela descrição e grupo do template e pelos valores não secretos, mostra quantas foram encontradas e abre os grupos recolhidos que tenham resultados.
- `.env.template`: nova diretiva `# @immutable CHAVE` para variáveis que não devem mudar depois de definidas (chaves de cifragem, credenciais de inicialização de bases de dados, nomes de projeto, base de dados ou bucket). No formulário, a variável com valor aparece fechada e marcada **Imutável**; o operador pode abri-la com o ícone de alterar ou, nos segredos gerados, gerar um novo valor, e vê um aviso de que isso só se justifica em situações excecionais. Recusada em variáveis com valor forçado (`!`). Guias PT/EN atualizados; o `.env.template` do Kaxafirme marca `PROJECT`, `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB`, `MINIO_BUCKET` e `ENCRYPTION_KEY`. Versão `v1.4.0`.
- Página da stack: o botão **Git pull + puxar imagens** / **Puxar imagens + redeploy** passa a chamar-se **Atualizar** e abre um diálogo em passos onde se escolhe o que atualizar — **Git** (só stacks Git), **Imagem** e **Redeploy**, os três ativos à partida. A ordem de execução é fixa e cada etapa só corre com a sua opção ativa: 1.º Git pull no servidor, ao avançar do primeiro passo (`POST /api/stacks/:id/git-pull`, que não puxa imagens nem toca nos containers); 2.º ajuste das variáveis, já com o `.env.template` que o pull trouxe, sempre que **Git** ou **Imagem** estejam ativos; 3.º download das imagens com as variáveis guardadas; 4.º redeploy. Sem **Redeploy**, o Git e as imagens são atualizados no servidor e as variáveis guardadas, mas os containers não são recriados. Só com **Redeploy**, as variáveis não são tocadas.
- Painel **Operações**: passa a ficar por cima dos diálogos e do respetivo escurecimento (antes ficava por baixo, ilegível, quando a operação era iniciada num diálogo como **Publicar domínios** ou **Atualizar stack**), continuando utilizável com o diálogo aberto.
- Atualizar/aplicar uma stack: o progresso passa a ser mostrado dentro do próprio diálogo (antes só no painel **Operações**, que fica escurecido por trás) — etapas numeradas (Git pull, Variáveis, Download das imagens, Redeploy) com a atual destacada e as desativadas riscadas, barra de progresso total, item em curso e registo das mensagens do servidor. Em caso de falha o diálogo mantém o registo e o erro.
- Editar e atualizar uma stack passam a funcionar em passos, como a criação (**Stack → Origem → Variáveis → Revisão**; na atualização **Atualização → Variáveis → Revisão**). A stack só é guardada no passo **Revisão**, que mostra o diff das variáveis face às que a stack tem agora — adicionadas, alteradas e removidas, com os valores secretos ocultos.
- Variáveis com `.env.template`: **Edição livre** (antes **Editar sem o template**, agora também na criação) põe o template de lado e devolve a lista simples, onde se acrescentam, removem e editam variáveis, incluindo no modo avançado, sem validação do template e com um aviso de que o resultado é da responsabilidade do operador. **Voltar ao formulário do template** repõe o formulário com os valores atuais.


### Chat e692c15e-c206-424c-a4d3-0ae5c10ccde2 (2026-12-11)

- `.env.template`: nova diretiva `@interpolate:texto {{CHAVE}}` (com `{{CHAVE|urlencode}}`) para valores padrão compostos a partir de outras variáveis, como URLs de base de dados e listas de origens. O valor acompanha as origens enquanto for igual ao calculado, o operador pode alterá-lo e **Repor valor calculado** devolve o padrão; `!@interpolate:` força o valor e deixa o campo só de leitura. Herda a ocultação de qualquer origem secreta.
- Formulário do template: variáveis derivadas (`@reference`, `@interpolate`) vazias apenas porque a sua origem ainda está a ser pedida deixam de aparecer em «Por configurar».
- Guias PT/EN com a secção «Valores padrão: pedir o mínimo ao operador» e a secção `@interpolate`. O `.env.template` do Kaxafirme usa `FRONTEND_URL` como padrão de `CENTRIFUGO_CLIENT_ALLOWED_ORIGINS`. Versão `v1.3.0`.

### Chat f0598db0-0e05-435d-a985-f5af5af414b0 (2026-12-11)

- Partilha de ambientes: um ambiente vinculado a um servidor fica registado no agente v2 desse servidor (namespace `environments`) e é recebido por todos os KaxaFirme que o gerem. Nomes duplicados ficam por resolver em **Definições → Ambientes → Ambientes partilhados**, com **Mesclar** ou **Ocultar**; também é possível mesclar dois ambientes locais. Migração `20261211180000_environment_shares`. Ver `docs/environments.md`.
- Recursos por ambiente: a página Recursos lista as stacks do ambiente atual, os recursos livres ou sem stack registada e os recursos de outros ambientes usados por este; os contadores dos separadores seguem o mesmo filtro.
- Nova stack (Origem): a conta Git vem primeiro, seguida da modalidade (selecionar repositório da conta ou outro repositório por URL); escolher um repositório preenche o URL e o branch por omissão. Novo `GET /api/git-accounts/:id/repositories` (GitHub e GitLab).
- Formulário do `.env.template`: variáveis em cartões por grupo, com nome e descrição à esquerda e valor à direita; as variáveis obrigatórias ainda sem valor válido aparecem destacadas no topo e regressam ao seu grupo quando ficam configuradas e perdem o foco. Modal de nova stack mais largo (880 px).
- Removida a pasta `service/` (diretórios vazios, sem uso).
- Repositórios da conta Git prontos de imediato: o backend mantém a lista de cada conta em memória (TTL de 5 min, renovada em segundo plano, `GIT_REPOSITORIES_PREWARM=false` desliga) e lê as páginas em paralelo; o formulário pré-carrega as listas ao abrir e reutiliza-as durante 5 min. `?fresh=1` força nova leitura.
- Branches de antemão: novo `GET /api/git-accounts/:id/branches?repository=` com a mesma cache de 5 min, pré-aquecida para os repositórios das stacks da conta, os já consultados e os 20 mais recentes; o campo Branch da nova stack sugere-os. Botão **Hidratar** no passo Origem volta a ler repositórios e branches do fornecedor Git, ignorando as caches.
- Codename **kxf — KaxaFirme (KXF)** documentado em `AGENTS.md` e `README.md`: novos identificadores, prefixos e variáveis usam `kxf-*`/`KXF_*`; os `kaxafirme-*` existentes mantêm-se por compatibilidade.


### Chat 7569b80a-4d0c-46fe-8e92-2deec8eb0053 (2026-12-11)

_(reserved — no entries yet)_


### Chat 7cac2c7f-cb7c-4389-b25c-b03a39c47cd7 (2026-12-10)

_(reserved — no entries yet)_


### Chat c50f72ff-a081-44c2-b9bb-437d573b1744 (2026-12-10)

- Alertas de segurança com menos falsos positivos: os auxiliares privilegiados do ecrã Acesso (SSH gate) passam a ter nome `kaxafirme-helper-sshgate-*` e a etiqueta `kaxafirme.helper`, o agente confia neles só com nome, etiqueta e imagem em conjunto (`docker.trustKaxafirmeHelpers`, ligado por omissão) e os containers `--rm` da mesma imagem partilham um único alerta (antes, cada nome aleatório abria 2 alertas, 89 pares em 35 minutos e 178 notificações).
- Leituras do anfitrião do ecrã Acesso (sessões SSH e estado do gancho) partilhadas durante 8 s e 15 s, para vários ecrãs abertos não multiplicarem containers privilegiados; terminar uma sessão lê sempre uma lista nova.
- Gravidade HTTP segue o resultado: exploits recusados (4xx/444/redirecionamento) descem um nível, respondidos com 2xx sobem um (um `/.env → 200` já não passa como médio); floods quase todos recusados descem um nível; 403 sobre muitos caminhos (enumeração) passam a `http.scan` médio em vez de `http.auth-bruteforce`; varrimentos 404 são médios.
- SSH: falhas só contra utilizadores inexistentes são médias; contas reais ou muita insistência são altas; novo alerta crítico `ssh.login-after-bruteforce` quando um endereço sinalizado por força bruta na última hora inicia sessão (e esse endereço deixa de ser tratado como cliente SSH de confiança). Etiquetas, descrições e interruptor da regra em pt-PT e en-US; documentação em `docs/security-alerts.md`.


### Desk nativo (2026-12-08)

- Migrada para `desk/` a distribuição nativa (sem Docker) do antigo repositório `kaxafirme-desk`: supervisor, launcher com atualizador por releases GitHub, shell Electron com assistente de setup, instaladores Linux/Windows e scripts de build/release/assinatura. Reutiliza os submódulos de `services/` e o `VERSION` do deploy; a stack Docker não foi alterada. As releases passam a usar por omissão o repositório `BrainsoftGIt/kaxafirme-deploy` (projetos `kaxafirme-desk-linux` e `kaxafirme-desk-win32`).

### Chat 5599805a-6db8-4445-84e7-708f155a8de4 (2026-12-07)

- CI/CD de stacks executado pelo agente v2 do servidor (agente 2.5.0): o agente segue a branch Git (ou as imagens no registry) por verificação periódica, valida webhooks GitHub/GitLab/Gitea/Forgejo ou de qualquer CI com o segredo da stack e faz o redeploy num container auxiliar, mesmo sem o KaxaFirme aberto.
- O backend materializa no servidor o mesmo script de "Git pull + puxar imagens" (verificado por SHA-256 pelo agente antes de cada execução), atualiza-o quando a stack muda e reencaminha os webhooks públicos (`POST /api/cicd/hooks/:stackId`) pelo túnel SSH.
- Separador CI/CD nos detalhes da stack (ativar, pausar, intervalo de verificação, URL e segredo do webhook, deploy e verificação manuais, histórico com registo), em pt-PT e en-US; documentação em `docs/cicd.md`.


### Chat e9bc8f79-f600-480b-ba05-f0e47e6799b9 (2026-12-02)

- Download de dumps permite selecionar várias bases de dados e descarregar um ficheiro por base, com opções partilhadas e repetição apenas das exportações pendentes em caso de erro.
- Exportação opcional de utilizadores/permissões em pacotes SQL ou arquivos MongoDB e restauro por upload de SQL, pg_dump personalizado, arquivos nativos, pacotes TAR e CSV/JSON, com traduções pt-PT/en-US e validação de integração.


### Chat 0b5842ff-0324-48ff-b8df-9c7873a6a984 (2026-12-02)

- Backup instantâneo e configuração de recursos selecionados reutilizam os formulários de regras e planos, com modalidade e opções por alvo, confirmação antes da execução e suporte a recursos independentes.
- Painel de operações mantém-se abaixo dos diálogos para permitir configurar novos backups enquanto existem jobs em execução.

- Backend de backup instantâneo com regras configuráveis sem targets/agendas permanentes, preservação de modalidades e destinos, e restauro de dumps únicos entre servidores.

- Restauro ao vivo com descoberta atualizada em todos os servidores e ambientes, prioridade ao contexto do destino e indicação de origens paradas ou servidores indisponíveis.

- Ambiente atual destacado no cabeçalho, com cores configuráveis e sugestões automáticas de cores vivas por distância visual; cores mantidas nos seletores e listas, com migração dos ambientes existentes.

- Integradas na `main` todas as branches locais e remotas do projeto e dos submódulos, preservando as funcionalidades atuais nos conflitos.
- Gestão de ambientes em árvore nas definições, com criação, edição, eliminação e associação de um servidor a vários ambientes.
- Seletor rápido do ambiente de trabalho na barra lateral; listas de stacks e servidores por ambiente e vista global de recursos com identificação do ambiente.
- Ambiente único por stack, escolha do ambiente na criação/importação/duplicação e migração entre ambientes sem mover ou reiniciar containers.
- Migração dos dados existentes para Geral e proteção contra ciclos, eliminação de ambientes ocupados e desvinculação de servidores com stacks.
- Traduções pt-PT/en-US, testes de integração PostgreSQL e documentação em `docs/environments.md`.
