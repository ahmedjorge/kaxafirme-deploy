# Pareamento de Servidor por `curl | sh` — Design

## Objetivo

Permitir que um utilizador cadastre um servidor remoto sem fornecer uma chave privada própria à aplicação. A aplicação cria um par ED25519 exclusivo, e um script executado no computador do operador instala apenas a chave pública no host remoto usando a autenticação SSH local do operador.

## Escopo

- A criação de um servidor começa com três opções: **Docker local**, **curl | sh** e **Manual**.
- A edição de um servidor existente mantém o formulário manual atual.
- O fluxo `curl | sh` pede inicialmente apenas o nome amigável e apresenta um comando copiável.
- O comando funciona com `/bin/sh` em Linux e macOS, exige `curl`, `ssh` e `ssh-keygen`, e não transporta nem registra senhas.
- A ausência de Docker não impede o cadastro: cria o servidor com aviso; quando Docker responde, a descoberta é iniciada automaticamente.

Não entram no escopo a remoção da chave remota, instalação de Docker, nem suporte a Windows.

## Modelo de dados

Adicionar `ServerPairing` no Prisma, com:

- `id` e `name`;
- `tokenHash`, SHA-256 de um token aleatório de alta entropia — o token em claro não é persistido;
- `privateKeyEncrypted`, gerada como chave SSH ED25519 e cifrada por `SecretsService` antes da gravação;
- `publicKey`, com comentário estável `kaxafirme-pairing`;
- `ownerUserId`, relacionado a `User`;
- `expiresAt`, definido para 15 minutos após a criação;
- `consumedAt` e `serverId`, inicialmente nulos;
- `completionHost`, `completionUsername` e `completionSshPort`, inicialmente nulos, para diagnóstico e estado.

Os índices cobrem `ownerUserId`, `expiresAt` e `serverId`. O registo de pareamento contém a chave privada cifrada até expirar, inclusive quando uma conclusão falha; após consumo não poderá criar outro servidor.

## API e autorização

O módulo `server-pairings` encapsula a criação, geração do script, validação do token e conclusão. Ele depende de `PrismaService`, `SecretsService`, `SshExecutionService`, `ServersService` (para descoberta) e cache/realtime onde já aplicável.

Endpoints autenticados:

- `POST /server-pairings`: requer permissão de gerir servidores; recebe somente `{ name }`; associa ao `CurrentUser`; devolve `{ id, status, expiresAt, command }`.
- `GET /server-pairings/:id`: requer a mesma permissão; procura por `id` e `ownerUserId` do utilizador autenticado; nunca devolve token nem chaves.

Endpoints por token:

- `GET /server-pairings/:token/install.sh`: sem JWT, encontra pelo hash e aceita somente token pendente e não expirado; devolve `text/x-shellscript` sem cache.
- `POST /server-pairings/:token/complete`: sem JWT; aceita `application/x-www-form-urlencoded` com `host`, `username` e `sshPort`; só aceita token pendente e não expirado.

O token é gerado com bytes aleatórios em formato URL-safe. A comparação sempre usa o hash; respostas para token inexistente, expirado ou consumido não revelam chave, proprietário ou dados internos.

## Script de bootstrap

O endpoint constrói o script exclusivamente com valores controlados pelo servidor: chave pública e URL de conclusão. O script:

1. verifica `curl`, `ssh` e `ssh-keygen` no `PATH`;
2. solicita host, utilizador e porta (22 ao aceitar vazio) pelo terminal; valida porta entre 1 e 65535 e recusa entradas que tornem a chamada SSH ambígua;
3. cria diretório temporário seguro e remove-o com `trap`;
4. usa `ssh` com a porta e destino como argumentos separados. A primeira ligação mantém a confirmação normal de host key;
5. após autenticação local, acrescenta de forma idempotente a chave pública a `~/.ssh/authorized_keys`, criando o diretório e aplicando permissões seguras;
6. usa `curl --data-urlencode` para enviar apenas host, utilizador e porta ao endpoint de conclusão;
7. apresenta a resposta segura do backend e retorna código não-zero em falha.

A senha nunca é lida pelo script, passada por argumentos, enviada com `curl`, incluída na URL ou escrita na saída. A autenticação por senha, agente SSH ou chave local é totalmente resolvida pelo cliente `ssh` no computador do operador.

## Conclusão, testes e estados

A conclusão valida os campos antes de qualquer criação. Em seguida, decifra a chave privada somente em memória e executa uma verificação SSH usando o serviço existente.

- Falha SSH: nenhuma linha `Server` é criada e o token não é consumido. A chave remota permanece, permitindo repetir apenas a conclusão até a expiração.
- Sucesso SSH: verifica Docker.
- Sucesso Docker: cria `Server`, consome o token na mesma transação lógica, invalida as consultas, e inicia sincronização/descoberta.
- Falha Docker: cria `Server`, consome o token e retorna `status: completed` com `docker.ok: false`, mensagem segura e `warning`.
- Corrida de duas conclusões: uma atualização condicional de `consumedAt: null` garante que apenas uma cria o servidor.

Diagnósticos expostos reduzem erros SSH/Docker a mensagens operacionais, removendo token, chave privada, conteúdo de `authorized_keys`, URLs credenciadas e qualquer variante de senha.

## Interface

Ao abrir “Novo Servidor”, sem `server` de edição, o diálogo mostra três cartões grandes e selecionáveis:

- **Docker local**: confirma/cria imediatamente o host `local`, utilizador `local` e porta 22;
- **curl | sh**: nome amigável, botão para gerar o pareamento, bloco de comando com cópia, data de expiração e polling de estado;
- **Manual**: revela o formulário atual para host, utilizador, porta e chave privada.

Depois de um comando ser gerado, o cartão `curl | sh` apresenta estados “aguardando instalação”, “concluído”, “concluído com aviso” e “erro recuperável”. Erro recuperável deixa o comando disponível até expirar. O frontend invalida `servers` ao sucesso. No modo mock, o fluxo é simulado sem expor segredos.

## Auditoria e proteção de segredos

Qualquer evento relativo ao pareamento utiliza um sanitizador comum. Os campos `token`, `tokenHash`, `privateKey`, `privateKeyEncrypted`, `publicKey`, `sshKey`, `password`, `senha` e variantes não aparecem em logs, auditoria, erro HTTP, telemetria nem payloads de estado. Apenas metadados seguros — ID de pareamento, proprietário, expiração, resultado, host/utilizador/porta após conclusão — podem ser registrados.

## Testes e verificação

- Backend: token cifrado/hasheado, expiração, uso único concorrente, autorização por proprietário, validação de host/utilizador/porta, nenhum servidor parcial em falha SSH, aviso sem Docker e sincronização com Docker.
- Script: pré-requisitos, porta 22 e porta específica, argumentos SSH seguros, corpo de conclusão codificado, e ausência de senha em argumentos e saída.
- Frontend: cartões dos três modos, fluxo manual preservado, cópia do comando, polling/progresso, sucesso com Docker, sucesso com aviso e erro recuperável.
- Qualidade: lint, testes e build de frontend e backend; geração Prisma/migração; verificação de chaves de i18n.
