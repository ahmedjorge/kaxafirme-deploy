# Snapshots de stacks

Um snapshot congela uma stack num instante: os **dados dos volumes** e **toda a configuração**
(Compose, variáveis de ambiente, repositório Git, origem Portainer). Nunca cria nem inicia uma stack:
é uma *origem de duplicação*, alternativa a uma stack viva.

## Fluxo

1. **Criar** — menu da stack → *Criar snapshot da stack* (Stacks e detalhe da stack). Escolhe-se o que
   interromper enquanto os arquivos são criados (nada / a stack / todos os serviços que usam os volumes),
   exatamente como na duplicação de uma stack viva. O progresso aparece nas operações em curso.
2. **Listar / gerir** — *Importar* → aba **Snapshots** (a aba **Stacks por importar** mantém a lista de
   stacks ainda não geridas). Cada snapshot mostra estado, servidor, volumes e tamanho, origem
   (Portainer/Git/commit) e permite eliminar.
3. **Duplicar** — *Duplicar* no snapshot abre o **mesmo formulário** da duplicação normal (nome, servidor,
   volumes vazio/partilhar/copiar/mapear, portas, nomes de containers, variáveis, versão Git). Todos os dados
   já vêm do snapshot; a diferença é que os volumes são restaurados dos arquivos e nada é interrompido.

## Como foi feito compatível com a duplicação

O snapshot é apresentado ao código de duplicação como uma **stack virtual** com id `snapshot:<id>`
(`virtualStackFromSnapshot`, [stack-snapshots.ts](../services/server/src/modules/stacks/stack-snapshots.ts)).
Os endpoints `/stacks/:id/duplicate-settings`, `duplicate-git-*`, `origin`, `env-analysis` e `duplicate`
aceitam esse id; por isso as etapas, validações, Git/Portainer, ajustes de portas e nomes, início
automático, verificação, cancelamento, **retoma e recuperação** são as mesmas. Só muda a origem dos dados:

| | Stack viva | Snapshot |
|---|---|---|
| Arquivos dos volumes | criados na hora (com interrupção) | já existem no servidor do snapshot |
| Transferência | `pipeCommandBetweenServers` | idem (mesmo servidor ou entre servidores) |
| Definição | lida da stack / Portainer / containers | guardada no snapshot (já resolvida) |
| Recuperação | procura a stack de origem | usa `originMetadata.sourceSnapshotId` |

O Compose das stacks sem Compose (descobertas) é **gerado no momento do snapshot** e guardado, e o
snapshot lembra que os volumes se identificam pelo nome (`usesGeneratedCompose`).

## Onde ficam os dados

- Arquivos: `$HOME/.kaxafirme/stack-snapshots/<id>/<n>.tar` no servidor da stack (publicados
  atomicamente a partir da área temporária de clonagem; a limpeza de clones nunca lhes toca).
- Metadados: tabela `StackSnapshot` (`definitionJson`, `volumesJson`). O token do repositório fica
  cifrado, como em `Stack`, e nunca é devolvido pela API.
- Eliminar um snapshot apaga os arquivos do servidor primeiro; se isso falhar, o snapshot é mantido.
  Um snapshot em criação ou em restauro não pode ser eliminado.

## API

| Método | Rota | |
|---|---|---|
| POST | `/stacks/:id/snapshots` | cria (`name`, `description`, `interruption`, `allowInconsistentSharedVolumes`, `gitAccountId`) |
| GET | `/stack-snapshots` · `/stack-snapshots/:id` | lista / detalhe |
| PATCH | `/stack-snapshots/:id` | renomeia / descrição |
| DELETE | `/stack-snapshots/:id` | elimina |
| POST | `/stacks/snapshot:<id>/duplicate` | duplica a partir do snapshot |
| GET | `/stack-snapshots/:id/export` · `POST /stack-snapshots/:id/share-link` · `GET /stack-snapshots/export/signed` | exporta (direto ou por link assinado) |
| POST | `/stack-snapshots/import` | importa um ficheiro (`file`, `serverId`, `name`) |
| POST | `/backups/import` | regista um ficheiro de backup num storage |

Criar, editar, eliminar e duplicar exigem `stacks.manage`; listar exige `stacks.view`. O acesso segue o
dono/grupo da stack de origem.

## Menu Backups: abas, exportar e importar

O menu **Backups** tem duas abas: **Backups** (lista de ficheiros de backup) e **Snapshots** (os snapshots).

- **Exportar um snapshot**: botão de download na aba Snapshots. O ficheiro é um tar (`.snapshot.tar`) com
  `manifest.json` (definição + volumes) e `volumes/<n>.tar`, transmitido do servidor sem passar por disco.
  Sai sem token do repositório nem contas Git/Docker Hub; **leva as variáveis de ambiente e os dados**, por isso
  deve tratar-se como segredo.
- **Importar um snapshot**: *Importar ficheiro* na aba Snapshots; escolhe-se o servidor onde ficam os arquivos.
  O ficheiro é validado (formato, tamanhos, nomes) antes de qualquer envio; o snapshot só fica "pronto" quando todos
  os arquivos chegaram e coincidem. Ao duplicar, escolhe-se a conta Git (não vem no ficheiro).
- **Exportar / importar backups**: o download de um backup já existia; *Importar backup* (aba Backups) guarda um
  ficheiro num storage e regista-o na lista, indicando tipo (volume, container, PostgreSQL/MySQL/MongoDB), servidor e
  nome do recurso, que é o que o restauro precisa.

## Regra "Snapshot da stack" nos planos de backup

Em *detalhes da stack → novo plano de backup → Regras*, o tipo **Snapshot da stack** cobre a stack inteira e
mostra o mesmo formulário do snapshot manual (nome, descrição, o que interromper). O nome é um modelo
(`{stack}`, `{rule}`, `{date}`, `{time}`). Não há storage nem compressão: o snapshot fica no servidor da stack.
A retenção é em **dias**: após cada execução removem-se os snapshots **dessa regra** mais antigos (o recém-criado
fica sempre). A execução corre como o dono do plano (target `STACK_SNAPSHOT`, opções em `BackupTarget.snapshotOptions`)
e aparece nos jobs como qualquer backup. A opção antiga "Snapshot Completo" do menu da stack foi retirada.

## Limites conhecidos

- Só volumes Docker `local` sem opções (o mesmo limite da duplicação com cópia); *bind mounts* não entram.
- Servidor local (sem SSH) não suporta criar snapshots de volumes.
- A captura de alterações do sistema de ficheiros dos containers (`docker commit`) não faz parte do snapshot.
- A criação de um snapshot ainda não pode ser cancelada a meio.
- Os arquivos ocupam disco no servidor até o snapshot ser eliminado; ao remover um servidor do KaxaFirme
  os arquivos não são apagados do host.

## Imagens no deploy

Snapshots novos guardam, por serviço, o ID da imagem usada pelo container e o digest de registo disponível. Na duplicação de uma stack ou de um snapshot, a etapa **Deploy** permite descarregar novamente as imagens declaradas ou usar as imagens exatas da origem. A opção exata verifica o ID antes de iniciar e falha se os serviços ou imagens não corresponderem. Imagens sem digest publicamente acessível precisam existir no servidor de destino; os arquivos do snapshot não incluem as imagens Docker. Snapshots antigos sem hashes podem ser restaurados com a opção de novo pull.
