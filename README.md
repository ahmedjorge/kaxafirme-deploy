# KaxaFirme (KXF) — kaxafirme-deploy

**KXF** é o codename do KaxaFirme. Use-o em identificadores, prefixos, variáveis de ambiente e documentação interna novos (`kxf-*`, `KXF_*`); o texto apresentado ao utilizador mantém o nome KaxaFirme. Os identificadores `kaxafirme-*` e `KAXAFIRME_*` existentes mantêm-se por compatibilidade. Regras em [AGENTS.md](AGENTS.md#codename).

Plataforma de backup e restore para stacks Docker, bancos de dados e snapshots de servidores. O projeto combina uma API NestJS, frontend React/Vite, PostgreSQL, Redis/BullMQ e armazenamento S3 com PGSTY Silo.

## Estrutura

- `services/server`: API NestJS, Prisma, workers BullMQ e execução de backup/restore.
- `services/app`: frontend React/Vite.
- `bin`: utilitários de compose, publicação e operações remotas.
- `deployment`: manifests de compose usados no deploy.
- `desk`: distribuição nativa **sem Docker** (Linux e Windows): supervisor, launcher, Electron, instaladores, atualizador por releases GitHub e scripts de build/release/assinatura. Ver [desk/README.md](desk/README.md). Não altera a stack Docker.

## Requisitos

- Node.js 22+
- npm
- Docker e Docker Compose
- PostgreSQL e Redis quando executar a API fora do Docker

## Configuração

Use [`.env.template`](.env.template) no assistente Kaxafirme para gerar um `.env` resolvido,
preencher os campos pedidos e rever as regras. Para Compose, guarde o resultado no ficheiro
privado `.env.main` usado pela instalação. Para execução isolada dos serviços, configure o
ficheiro privado correspondente. Não copie o template diretamente nem o passe ao Compose.

O assistente gera valores diferentes para os segredos locais. Na configuração manual, use `openssl rand -hex 32`. Para `MINIO_ACCESS_KEY`, use no máximo 20 caracteres (por exemplo, `openssl rand -hex 10`). Preencha pelo menos `JWT_SECRET`, `ENCRYPTION_KEY`, `POSTGRES_PASSWORD`, `REDIS_PASSWORD`, `MINIO_ACCESS_KEY`, `MINIO_SECRET_KEY`, `CENTRIFUGO_API_KEY` e `CENTRIFUGO_TOKEN_HMAC_SECRET`. `BACKUP_AGENT_TOKEN` é obrigatório quando o agente está ativo. `ENCRYPTION_KEY` deve ter 64 caracteres hexadecimais. O Compose falha cedo se um segredo obrigatório estiver vazio; os valores de exemplo não são credenciais válidas. Numa instalação existente, preserve a `ENCRYPTION_KEY` atual: trocá-la sem migrar os dados torna ilegíveis as credenciais já guardadas.

Antes de atualizar uma instalação existente, mantenha no `.env` as credenciais em uso pelo PostgreSQL, pelo Redis e pelo armazenamento S3. Para trocar o MinIO local pelo Silo, siga o [procedimento de migração do volume](docs/minio-deployment.md#migrar-o-armazenamento-docker-para-silo).

Variáveis importantes do backend:

- `DATABASE_URL`: conexão PostgreSQL usada pelo Prisma.
- `REDIS_HOST`, `REDIS_PORT` e `REDIS_PASSWORD`: fila BullMQ.
- `JWT_SECRET`: segredo para assinatura dos tokens.
- `ENCRYPTION_KEY`: chave hexadecimal de 64 caracteres para criptografia de segredos.
- `FRONTEND_URL`: origem CORS permitida; por omissão `https://kaxafirme.local.com` (também usada nas origens do Centrifugo).
- `KXF_BINDNET_AUTOPAIR`: `false` desativa o emparelhamento automático pedido pelo Bindnet (por omissão ativo; ver [publicação de domínios](docs/domain-publication.md#emparelhamento-automático-com-o-bindnet)).
- `SSH_KNOWN_HOSTS_FILE`: opcional fora do Compose; vazio usa `~/.local/state/kaxafirme/ssh_known_hosts`. O Compose define o caminho persistente em `/opt/app/data`.

Variáveis do frontend:

- `VITE_DATA_MODE=api` para usar a API real.
- `VITE_API_BASE_URL=/api` quando usar o proxy do Vite ou o Nginx empacotado.

## Executar com Docker

```bash
docker compose up --build
```

Nenhum ficheiro Compose publica portas no host. A aplicação é servida pelo nginx do
[Bindnet](docs/domain-publication.md), ligado à rede externa `wnet`:

- Aplicação: `https://kaxafirme.local.com` (o Bindnet emparelha-se sozinho com o KaxaFirme e publica o frontend; a API está em `/api` na mesma origem).
- Rede interna: o frontend escuta na porta `80` do container, a API na `3150` e o Silo na `9000` (consola `9001`), acessíveis apenas pelas redes Docker.

O dispositivo tem de usar o DNS do Bindnet e confiar na sua CA. Sem o Bindnet, aceda ao
frontend a partir de outro container na `wnet` (por exemplo `http://main.frontend.kaxafirme.wnet`).

O restore por URL aceita ficheiros HTTP/HTTPS em endereços públicos, segue até cinco redirecionamentos e bloqueia endereços privados/reservados. Para um host interno conhecido, adicione apenas o nome exato a `BACKUP_RESTORE_ALLOWED_HOSTS` (lista separada por vírgulas). As impressões de URL nos logs omitem query strings.

Para acompanhar os temporários, consulte `GET /api/temp-storage`. `filesystemTotalBytes`, `filesystemAvailableBytes` e `filesystemUsedBytes` descrevem o disco Docker que contém `/tmp` (o volume local partilha o filesystem do host); `totalBytes` mede os ficheiros dentro de `/tmp`, e `managedBytes` mede os artefactos reconhecidos pelo backend. Os campos `backupWorkBytes` e `backupWorkFilesystemAvailableBytes` mostram o volume separado usado pelo agente Go. `POST /api/temp-storage/cleanup` remove entradas antigas de toda a raiz temporária privada do backend, incluindo ficheiros com nomes desconhecidos; mesmo com `force=true`, operações ativas e ficheiros alterados nos últimos 30 minutos são preservados. Quando o espaço livre cai abaixo da reserva mais `BACKEND_TEMP_CLEANUP_PRESSURE_BYTES`, a limpeza ignora a retenção normal e remove tudo o que esteja inativo há pelo menos 30 minutos.

O backend e o agente de backup interrompem novas gravações antes de deixar menos de 1 GiB livre por padrão. Snapshots e restores por shell verificam também o espaço do diretório temporário durante a criação ou extração dos arquivos. Diretórios remotos órfãos de snapshots de stack são removidos após 24 horas; sob pressão, também são removidos os inativos mais recentes. Ajuste `BACKUP_TEMP_MIN_FREE_BYTES` e `BACKUP_WORK_MIN_FREE_BYTES` se os volumes tiverem outra capacidade. Restauros reservam espaço antes do download quando o tamanho é conhecido; uploads e downloads por URL verificam o espaço durante a gravação e libertam a reserva à medida que os bytes são persistidos. As reservas de espaço e o limite de concorrência de restore são partilhados entre instâncias do backend através do Redis. O agente limpa artefactos antigos após `BACKUP_WORK_CLEANUP_MAX_AGE_HOURS` e, sob pressão, elimina os inativos até recuperar a reserva e a margem definidas por `BACKUP_WORK_CLEANUP_PRESSURE_BYTES`. O heartbeat e a atividade recente dos ficheiros preservam artefactos ainda em geração ou transferência, mesmo se um marcador falhar. Reduza `BACKUP_RESTORE_UPLOAD_MAX_BYTES` para limitar o tamanho máximo de ficheiros recebidos. Downloads por URL têm um limite total (`BACKUP_RESTORE_URL_TIMEOUT_MS`) e um limite por inatividade (`BACKUP_RESTORE_URL_IDLE_TIMEOUT_MS`), ambos configuráveis. Restauros de volumes Docker usam staging e rollback temporários para proteger os dados existentes durante a substituição; o volume Docker precisa de espaço adicional enquanto o restore decorre.

Segredos existentes continuam aceites para permitir atualizações sem invalidar sessões ou dados cifrados; valores com menos de 32 bytes ou repetitivos geram um aviso no arranque para facilitar a rotação planeada.

## Desktop nativo (sem Docker)

Além do Docker, o projeto gera pacotes Linux/Windows que levantam toda a instância como processos nativos em 127.0.0.1. Reutiliza os submódulos de `services/` e a versão do `VERSION`:

```bash
cd desk && scripts/build-linux.sh      # -> desk/dist/linux + pacote em desk/dist/release/
cd desk && scripts/build-windows.sh    # -> desk/dist/win32 (cross-compilação; não validado em Windows real)
```

Detalhes, requisitos, instalação e atualizações em [desk/README.md](desk/README.md).

## Backend

```bash
cd services/server
npm install
npm run prisma:generate
npm run prisma:migrate
npm run start:dev
```

Scripts úteis:

- `npm run build`: compila a API.
- `npm run test`: executa testes `node:test` em `src/**/*.spec.ts`.
- `npm run lint`: executa ESLint.
- `npm run prisma:deploy`: aplica migrations em ambiente de deploy.

Endpoints principais:

- `POST /api/auth/login`
- `GET /api/auth/me`
- `GET /api/servers`
- `POST /api/servers/:id/sync`
- `GET /api/targets`
- `POST /api/jobs/enqueue`
- `GET /api/backups`
- `POST /api/backups/:id/restore`
- `GET /api/audit-logs`
- `GET /api/health`

## Frontend

```bash
cd services/app
npm install
npm run dev
```

O modo `mock` usa dados locais para prototipagem. O modo `api` consome o backend real e requer login.

## Funcionalidades atuais

- Autenticação JWT e RBAC para rotas administrativas.
- CRUD de servidores, storages, targets, stacks, contas Docker Hub e usuários.
- Stacks Git com ação de atualização que sincroniza a branch, usa o `VERSION` do repositório quando existe, faz pull das imagens e reaplica o Compose; os detalhes mostram a tag e o ID da imagem em cada container.
- Descoberta remota via SSH de containers, stacks Compose e volumes.
- Agendamento e execução de backups via BullMQ.
- Backups remotos de `docker`, `container`, `postgres`, `mysql` e `server_snapshot`.
- Restore de `docker`, `postgres`, `mysql` e `server_snapshot`.
- Replicação para storages configurados.
- Audit logs para ações mutáveis da API.

## Limitações conhecidas

- MongoDB ainda não está implementado no fluxo operacional.
- Restore de containers Docker ainda depende da cobertura existente do serviço de restore e deve ser validado em ambiente real antes de produção.
- Rate limiting, CSRF protection, métricas Prometheus e notificações por email ainda não estão implementados.
- A documentação OpenAPI/Swagger ainda não foi adicionada.

## Templates de ambiente e normas descarregáveis

O assistente de criação de stack importa `.env.template` e gera seletores para opções simples
ou múltiplas (`@choose`, alias `@opts`), yes/no (`@yn`), booleanos (`@boolean`) e intervalos
numéricos (`@number`). Um sufixo `=valor` define o padrão, mantendo os valores existentes nas
atualizações. Seleções múltiplas são guardadas em CSV na ordem das opções.

No passo de variáveis, **Descarregar normas do .env.template** fornece um ficheiro `.md` em
português ou inglês conforme o idioma da interface. O documento inclui todas as diretivas,
limites, regras de segredos e exemplos. Ver [norma de manutenção](docs/env-templates.md).

Em **Definições → Assinatura**, o KaxaFirme guarda os certificados de assinatura de código num
servidor e assina os executáveis Windows das compilações através do cliente `kxf sign` (`cli/`). Ver
[assinatura de binários](docs/binary-signing.md).

Em **Cofre**, o KaxaFirme guarda senhas de sistemas cifradas de ponta a ponta: as de cada servidor
ficam no próprio servidor (o agente só vê blocos opacos) e são partilhadas com os KaxaFirmes a quem
um membro deu acesso; as privadas ficam só na instância de cada pessoa, sob uma senha-mestra. As
senhas exportam-se e importam-se num ficheiro protegido por uma senha forte, e um KaxaFirme pode ser
banido de um servidor. Ver [cofre de senhas](docs/vault.md), incluindo os limites do modelo.

O mesmo documento pode ser lido dentro da aplicação em **Documentação** (`/documentation`), aberta
pelo botão **Documentação** da página inicial: a página mostra o guia formatado, com índice de secções, permite alternar entre
português e inglês e descarrega o `.md` do idioma em leitura. Os documentos publicados estão
registados em `services/app/src/lib/docs-library.ts`.

O próprio `.env.template` usa descrições bilingues, grupos, campos opcionais, formatos e
condições para email, monitorização e agente de backup. `@reference` acompanha a origem e
herda a ocultação de segredo; `@keypair` gera pares RSA correspondentes quando necessários
nos projetos geridos. `@interpolate:texto {{CHAVE}}` compõe um valor padrão a partir de outras
variáveis (URLs de ligação, listas de origens; `{{CHAVE|urlencode}}` codifica, `{{CHAVE|host}}` extrai o domínio de uma URL): acompanha as origens até o operador escrever
outro valor, que pode depois repor. `!@interpolate` recalcula em cada resolução e continua editável;
ao atualizar uma stack, o formulário permite manter o valor anterior ou repor um dos valores
aplicados em atualizações passadas («Valores anteriores», até 10 por variável). Variáveis derivadas cuja origem ainda está a ser pedida não
aparecem em «Por configurar». `# @immutable CHAVE` deixa fechada no formulário uma variável que não
deve mudar depois de definida; o operador pode abri-la, com aviso. Os guias PT/EN descarregáveis incluem todas estas diretivas e a
ordem de escolha para pedir o mínimo ao operador. `CHAVE=!@network:subnet:REDE` (v1.9.0) vale as
sub-redes da rede Compose `REDE` da própria stack: o servidor resolve-a em cada deploy, criando a rede com as etiquetas do
Compose se ainda não existir, e o formulário mostra-a só de leitura. Serve para valores que só existem depois de a rede, como
`AUTH_TRUSTED_PROXY_CIDRS` do FlowCore; ver `docs/env-templates.md` e os guias.

`# @shared CHAVE serviço:campo` (v1.16.0) indica que credencial de um serviço de infraestrutura a variável leva.

`# @dynamic PREFIXO_` declara variáveis cujos nomes o template não conhece: ao colar um bloco, as que têm esse prefixo são
guardadas sem aceitação uma a uma, e o formulário oferece remover as que um bloco novo já não traz.

### Serviços partilhados

Várias stacks do mesmo servidor podem usar um só PostgreSQL, MySQL/MariaDB, MongoDB, S3, Redis, Meilisearch ou Centrifugo,
gerido pelo KXF, com utilizadores e dados separados. Escolhe-se no formulário da nova stack, no separador
**Infraestrutura** de uma stack existente (a migração leva os dados, nos dois sentidos) e gere-se em **Serviços
partilhados**. Ver [docs/shared-services.md](docs/shared-services.md).

### Resolver um template na pasta do projeto

`kxf env resolve [<stage>]`, na raiz de um projeto, abre uma janela nativa com este mesmo formulário e grava o resultado
em `.env.<stage>`, sem importar o projeto para o KXF e sem precisar do servidor. Os stages vêm do `kaxf.yml`; um
ficheiro existente mantém valores, comentários e variáveis próprias, e nada é gravado antes da revisão. Ver
[`docs/env-resolve.md`](docs/env-resolve.md).

### Publicar os domínios de uma stack local

`kxf domains publish`, na pasta do projeto, publica no Bindnet os domínios do `publish.template`; `--auto` publica tudo sob um
domínio base e `kxf domains publish <serviço> <domínio>` publica um serviço. Ver [`docs/kxf-domains.md`](docs/kxf-domains.md).

Configuração unificada: [`kaxf.yml`](kaxf.yml); binários e compatibilidade de promoção: [guia KXF](docs/kxf-binaries.md).
