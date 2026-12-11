# Backups e destinos geridos por servidor

Estado em 2026-12-11, após a reinicialização solicitada: Local, Brainsoft e Credial ficaram sem backups, targets, planos ou configurações de storage nos registos atuais. Os registos das stacks geridas foram removidos da instalação; os containers e volumes Docker foram mantidos. Os relatos de migração e planos ativos nas secções seguintes documentam o estado anterior a esta limpeza.

## Reinicialização e revisão de gestão — 2026-12-11

A limpeza foi autorizada para os três servidores e limitada aos dados de backup identificados pelos manifestos. Os agendamentos foram desativados antes da eliminação; não havia backups nem restauros em curso. Os objetos foram removidos pelos endpoints autenticados dos agentes ou pelo executor de storage local, antes de apagar os registos. Não foram esvaziados buckets inteiros nem removidos volumes Docker.

| Local | Backups removidos | Targets removidos | Storages removidos | Registos de stacks removidos |
| --- | ---: | ---: | ---: | ---: |
| Instalação local | 8 | 1 | 1 | 10 |
| Brainsoft | 58 | 10 | 2 | — |
| Credial | 47 | 8 | 1 | — |

Não havia grupos de planos nos registos consultados. Foram removidos também 26 jobs locais e os agendamentos BullMQ correspondentes. A verificação final confirmou zero ficheiros, targets, planos e storages nos agentes, zero registos locais e o bucket local sem objetos. Não havia pipelines CI/CD nos agentes. Os volumes históricos e as cópias de segurança em volumes Docker permanecem, de acordo com a indicação de manter os volumes.

O código do agente 2.12.5 acrescenta filtros por storage, target, pesquisa literal e tamanho antes da paginação, com contagem e tamanho totais calculados sobre todos os resultados. Índices por data/ID e storage suportam a navegação sem transferir o registo inteiro. A interface só usa este contrato quando o agente anuncia `fileFilters`; com agentes antigos, conserva o modo de ficheiros carregados e identifica os totais como parciais.

A revisão foi aplicada ao frontend e backend locais, ambos saudáveis, e os agentes Brainsoft e Credial foram confirmados em 2.12.5. Os dois anunciaram `fileFilters: true` e devolveram zero ficheiros, bytes, targets, storages e planos após a atualização. A nova restrição de stacks passou num teste no PostgreSQL real: duas inserções homónimas em servidores diferentes foram aceites e a terceira no mesmo servidor foi recusada. Toda a transação de teste foi revertida, sem criar stacks persistentes.

A lista de volumes passa a combinar os agendamentos desta instalação e dos agentes apenas para os servidores selecionados e autorizados. Os nomes de volume são associados ao servidor para evitar cruzar recursos homónimos; uma falha de consulta aparece como estado por confirmar. Um agendamento ativo não comprova consistência nem restauro funcional. A medição de tamanhos usa uma fila de dois pedidos e deixa de terminar após os primeiros 60 volumes.

A eliminação local deixa de ignorar erros de storage: mantém o manifesto e as réplicas se qualquer remoção física falhar, permitindo repetir a operação. Um ficheiro local já ausente é tratado como removido; erros de permissões e outros erros de filesystem são propagados. Os três formulários partilham a mesma explicação sobre consistência de volumes de bases de dados em execução.

Stacks com nomes iguais são admitidas em servidores diferentes na criação, importação e duplicação. A API verifica o nome no servidor de destino dentro da transação e a base de dados tem uma restrição composta por servidor/nome. Mantém-se a recusa de nomes repetidos no mesmo servidor.

A análise e a adoção pelo Portainer também consultam apenas as stacks do servidor escolhido. Regras antigas de snapshot sem `serverId` só podem resolver uma stack do servidor local; não selecionam uma stack remota homónima.

Validação desta revisão: 327 testes da interface e 582 do backend passaram (cinco testes do backend ignorados), além de `go test -race ./...`, compilação, verificação de tipos, lint dos componentes e hooks principais alterados, e `make check-i18n` com 4.798 chaves alinhadas. Não foi realizado um novo ensaio de restauro de produção após a limpeza.

### Diferenças que permanecem entre os executores

| Operação | Instalação local | Agente autónomo |
| --- | --- | --- |
| Gestão de targets, planos, ficheiros e S3/MinIO | Sim | Sim |
| Opções e scripts de dumps lógicos | Sim | Sim, conforme capacidades anunciadas |
| Restauro integrado de volume para volume novo | Sim | Sim |
| Restauro integrado de dump lógico | Sim | Ainda não |
| Disco local e várias réplicas por regra | Sim | Ainda não |
| pgBackRest completo, diferencial e incremental | Sim | Sim, a partir do agente 2.12.9 |
| Outros backups físicos e snapshots de stacks | Sim | Sim, a partir do agente 2.12.10 |

As opções ausentes continuam explícitas na seleção do executor. Esta revisão não converte automaticamente métodos nem constitui um ensaio de restauro de dados de produção.

### Snapshots de stacks e backups físicos autónomos — agente 2.12.10

O agente passa a anunciar `stackSnapshots` e `physicalBackups`. Os planos e backups instantâneos conservam os mesmos métodos do executor local: XtraBackup, MariaDB Backup e RDB de Redis, Valkey e KeyDB, em modo completo, diferencial ou incremental. As opções são verificadas antes da preparação de destinos; agentes antigos pedem atualização sem converter o método escolhido. Cada arquivo físico contém a sua base e os incrementos necessários, com compressão e SHA-256, permitindo restaurá-lo independentemente dos arquivos anteriores. Uma base ausente inicia uma cópia completa; uma base existente que não possa ser obtida ou verificada provoca falha, preservando os backups existentes.

Os scripts físicos são gerados a partir do executor TypeScript, que continua a ser a fonte comum: `cd services/server && node --import tsx scripts/sync-agent-physical-scripts.cjs --check`. XtraBackup e MariaDB Backup exigem a ferramenta compatível na imagem da base de dados e o ficheiro `/etc/kaxafirme/physical-backup.cnf`; RDB exige o CLI e o verificador do respetivo motor. A preparação de incrementos também reconhece `--prepare-incremental-from-dir` nas versões de XtraBackup que o disponibilizam. O restauro verifica tamanho, checksum e caminhos do TAR antes de criar um volume novo; executa a preparação numa cópia isolada da imagem identificada no backup. Não substitui o volume em produção. Essa imagem e a versão da ferramenta têm de continuar disponíveis no servidor.

Os snapshots são guardados no volume persistente do agente, sem destino S3 obrigatório. Cada execução lê os containers e volumes atuais do projeto Compose, regista a configuração efetiva e cifra o manifesto que inclui as variáveis. Copia os volumes Docker nomeados; bind mounts conservam a configuração, mas os seus dados externos não são incluídos. Réplicas com o mesmo nome de serviço são recusadas em vez de serem silenciosamente reduzidas a um container. Os snapshots completos são listados no separador de snapshots e no servidor externo, com exportação `.snapshot.tar`, eliminação e o mesmo formulário de restauro/duplicação. O restauro importa uma cópia portátil verificada para o fluxo existente; o staging usa a reserva de espaço temporário e `BACKUP_RESTORE_UPLOAD_MAX_BYTES`.

As três políticas de interrupção são explícitas: nenhuma, a stack ou todos os serviços que usam os volumes. Volumes partilhados bloqueiam a interrupção só da stack, salvo confirmação de inconsistência. O agente regista os IDs imutáveis dos containers antes de os interromper e tenta retomar apenas os que estavam a executar. Conserva o registo em caso de falha e repete a recuperação no arranque e nos minutos seguintes. Os diretórios e processos dos backups físicos também têm um registo de recuperação, limitado aos marcadores de cada operação. A retenção dos snapshots elimina os antigos após uma execução bem-sucedida, conserva o mais recente e protege as exportações em curso.

A API exige acesso ao servidor; preparar fontes, executar regras de snapshot e exportar/restaurar o seu conteúdo exige gestão de stacks. Os links assinados ficam vinculados ao servidor e ao snapshot. As novas mensagens existem em pt-PT e en-US. Os ensaios Docker isolados validaram Redis e MariaDB nos três modos, com restauro em volumes novos, e snapshots com volumes partilhados, exportação portátil e recuperação dos serviços interrompidos. Estes ensaios não alteraram serviços de produção.

A atualização efetiva exige um build do KaxaFirme com o binário 2.12.10. Depois de iniciar essa versão, a primeira ligação a cada servidor compara a versão e o digest e atualiza o agente automaticamente, conservando o volume de dados. Esta alteração de código não constitui implantação nos servidores existentes.

### pgBackRest autónomo — agente 2.12.9

O formulário mostra os mesmos três métodos PostgreSQL nos executores local e externo: completo, diferencial e incremental. O agente persiste `pgbackrestType` nos targets e planos, valida a capacidade `pgbackrest` antes de preparar destinos e executa os backups no servidor mesmo com o KaxaFirme desligado. A primeira execução é completa quando não existe uma base no repositório; as seguintes conservam o modo escolhido.

A preparação é encaminhada para o agente do servidor dos recursos, exige acesso ao servidor, gestão de servidores e targets e confirmação escrita do nome do container. Instala pgBackRest e certificados CA, guarda a configuração cifrada, configura o arquivo de WAL e reinicia apenas quando necessário e confirmado. Preserva `wal_level=logical` e `archive_mode=always`. Os backups agendados nunca reiniciam o PostgreSQL, não substituem uma configuração divergente e podem repor a instalação aprovada quando o container é recriado.

O repositório exige HTTPS com certificado válido e tem um prefixo por identidade de agente e container. As credenciais seguem pelo stdin do Docker e não aparecem nos argumentos ou nas respostas. A retenção é contagem de completos, delegada ao pgBackRest para manter as dependências e o WAL. Como no executor local, o resultado fica no histórico de jobs e no estado do repositório; não é criado um falso TAR ou dump SQL na lista de ficheiros. O explorador recusa a eliminação direta dessa cadeia. O cancelamento identifica e termina o processo deste backup sem parar o PostgreSQL nem o arquivo contínuo de WAL.

Validação: testes unitários e de concorrência do agente, testes do formulário, gravação/reabertura dos três modos e permissões da API. Um ensaio Docker isolado usou PostgreSQL 15 e MinIO com certificado de teste validado, executou completo/diferencial/incremental e restaurou o último backup para outro PGDATA e outra porta, recuperando as três linhas esperadas. Os containers, rede e dados temporários desse ensaio foram removidos. O restauro integrado pela interface continua limitado aos tipos já suportados; este ensaio não atualiza agentes nem altera bases de produção.

### Explorador de ficheiros dos destinos externos — agente 2.12.8

“Gerir ficheiros” reutiliza `StorageFilesDialog` nos destinos locais e nos agentes, com navegação por pastas, breadcrumbs, pesquisa, seleção múltipla, downloads, partilha temporária e eliminação. O explorador externo consulta os objetos reais do bucket configurado no agente, incluindo ficheiros sem manifesto de backup; não apresenta a tabela de histórico de backups. A listagem percorre as páginas S3 e não requer permissão para listar todos os buckets. Cada destino autónomo continua limitado ao seu bucket configurado.

Os pedidos e a cache distinguem servidor, destino, bucket e pasta. A API verifica acesso ao servidor e permissões de storage antes de contactar o agente. Os links assinados incluem servidor, destino, bucket, chave e validade; o download é transmitido pelo agente, sem carregar o ficheiro inteiro na memória do navegador. Agentes anteriores à capacidade `storageFileExplorer` apresentam uma indicação de atualização.

A eliminação exige gestão de storage e confirmação. Não permite apagar a raiz do bucket, bloqueia destinos com backups ou restauros em curso e preserva objetos referenciados por outro destino. Os manifestos só são removidos após a eliminação física bem-sucedida; a interface atualiza ficheiros, histórico e utilização também após uma falha parcial. Foram acrescentados testes da interface, de permissões e links assinados na API e de um servidor HTTP S3 simulado. Esta revisão do código não confirma implantação em produção.

### Preparação automática de MinIO — agente 2.12.7

O código do agente 2.12.7 acrescenta `localMinioProvisioning` e `POST /v2/backups/storages/local-minio`. Com esta capacidade, “Usar MinIO local” prepara o serviço no próprio servidor selecionado: cria o volume Docker `kaxafirme_minio_data`, monta-o em `/data` no container `kaxafirme-minio` e publica API e consola apenas em loopback, nas portas 3154 e 3155. Cria o bucket e verifica escrita, leitura e remoção antes de registar o destino no SQLite desse agente.

As credenciais geradas ficam cifradas no agente antes da criação dos recursos, permitindo repetir uma preparação interrompida. Um serviço persistente existente é reutilizado, incluindo o destino e as suas credenciais quando já registados; um container parado é iniciado. A preparação nunca elimina containers ou volumes e recusa adotar um volume isolado de origem desconhecida ou um container sem persistência em `/data`. Uma falha conserva os recursos para diagnóstico e nova tentativa.

A operação exige acesso ao servidor e permissões de gestão de servidores e storage. Agentes antigos apresentam uma indicação de atualização. Esta alteração foi validada em testes de Docker simulado e HTTP S3, incluindo criação do bucket e verificação do destino; não representa uma instalação ou atualização em servidores de produção.

### Destinos dos servidores externos — comportamento anterior, agente 2.12.6

A barra de Destinos dos agentes inclui os mesmos atalhos da instalação: grupos de storage, preparação da instalação de MinIO e configuração de um MinIO local ao servidor selecionado. A interface verifica a capacidade `storageGroups` antes de permitir a gestão de grupos num agente antigo.

Os grupos e os seus membros ficam no SQLite do agente. As escritas exigem a revisão esperada, validam que todos os destinos pertencem a esse agente e verificam o acesso ao servidor e a permissão de gestão de storage na API. Um destino associado a um grupo não pode ser eliminado sem resolver a associação. Remover o grupo mantém os destinos e os ficheiros. O seletor de destinos usa os grupos como filtro; cada regra autónoma continua a escolher um destino explícito e não muda automaticamente quando o grupo é editado.

“Usar MinIO local” configura o MinIO do próprio servidor, por omissão em `http://127.0.0.1:3154`, ou abre a configuração já registada desse MinIO, preservando as credenciais existentes numa edição. Na criação, o utilizador fornece as credenciais e pode testar a ligação a partir do agente.

O instalador gera credenciais no navegador e um comando para executar no servidor escolhido. Neste contexto, a API e a consola ficam ligadas a `127.0.0.1`; o agente usa a ligação local. O botão de utilização dos dados transfere a configuração para o formulário do agente. A instalação efetiva continua a ser uma ação explícita no terminal do servidor.

Esta revisão foi aplicada ao frontend e backend locais, ambos saudáveis, e confirmada nos agentes Brainsoft e Credial em 2.12.6 com `storageGroups: true`. Passaram 332 testes da interface, 583 do backend (cinco ignorados), os testes Go com deteção de corridas, os builds, a verificação de tipos, `make check-minio-installer` e `make check-i18n` com 4.811 chaves alinhadas. A validação operacional não instalou MinIO nem criou destinos ou grupos reais.

## Estado encontrado

- A API local guarda `BackupTarget`, `BackupPolicyGroup`, `Storage`, `BackupJob`, `BackupFile` e `SystemError` no PostgreSQL local. O BullMQ/Redis local agenda e executa os backups. Quando este KaxaFirme está desligado, os agendamentos param.
- Antes desta implementação, o agente v2 guardava apenas o estado operacional partilhado em SQLite e executava capturas solicitadas pela aplicação. O registo de targets, credenciais, planos, histórico e erros e o agendamento autónomo foram adicionados na versão 2.12.0.
- A base local consultada contém um target Docker e um storage MinIO, ambos do servidor Local, oito ficheiros de backup e nenhum plano ou storage group. Não contém targets ou planos da Brainsoft ou da Credial.
- A Brainsoft mantém os containers da antiga instalação do KaxaFirme parados e os seus volumes PostgreSQL, MinIO e de backup. Uma cópia isolada do volume PostgreSQL confirmou 17 targets: 10 da Brainsoft, 6 da Credial e 1 da Siage. Há quatro storages MinIO, nenhum grupo de storage ou plano de grupo, 2.619 jobs e 107 ficheiros. A Credial tem um MinIO ativo e volumes locais, mas não foi identificada uma base de dados KaxaFirme ativa.
- Os seis targets da Credial usam o storage `MinIO credial` e cron `0 0 * * *`, com retenção de sete dias. A base antiga guarda 915 jobs concluídos, cinco falhados e 42 ficheiros relacionados com estes targets. O último ficheiro é de 2026-12-07; o target `credial-prod_app_contract_data` tinha estado `ERROR`. Isto é histórico, não confirmação de que os objetos ainda existem ou de que as credenciais funcionam.
- Uma verificação de leitura no MinIO da Credial confirmou que as credenciais antigas ainda acedem ao bucket e que os 42 objetos de backup existem com os tamanhos registados. O tamanho e SHA-256 de uma amostra foram confirmados e o TAR gzip pôde ser aberto; ainda não houve restauro funcional dos dados reais. Nenhum objeto histórico foi alterado nessa verificação.
- Os seis volumes correspondentes (`cpanel_nginx-ui`, `cpanel_nginx-www`, `credial-prod_app_contract_data`, `credial-prod_app_invoice_data`, `credial-prod_mongo_data`, `credial-prod_pg_home`) existem na Credial, onde `kaxafirme-minio` está ativo. A cópia temporária de auditoria do PostgreSQL foi removida após a leitura; o volume original permanece na Brainsoft.
- Os backups de volumes de MongoDB e PostgreSQL em execução exigem uma estratégia de consistência verificada, como dump lógico ou snapshot coordenado. A simples cópia TAR de um volume ativo não garante restauro válido; este é um bloqueio para ativar automaticamente esses planos.
- A Credial já usa `kaxafirme-nginx` ativo; o antigo `cpanel-nginx-ui-1-pre-kaxafirme-*` está parado. A inspeção do container ativo confirmou três montagens: `nginx-etc` em `/etc/nginx`, `ssl` em `/etc/nginx/ssl` e `cpanel_nginx-www` em `/var/www`. O target `cpanel_nginx-ui` refere um volume antigo e **não deve ser reativado**. O target `cpanel_nginx-www` ainda aponta para um volume em uso, mas precisa de uma nova captura e verificação antes de ser ativado. `nginx-etc` e `ssl` precisam de novos planos para proteger a configuração e os certificados atuais. Há outros volumes Credial recentes sem correspondência nos seis planos antigos, que devem entrar na pré-visualização de cobertura.
- Os erros locais não têm identidade estável do servidor. Há dezenas de milhares de entradas de `monitoring` e `notifications.whatsapp`; uma transferência direta para o agente atribuiria origem incorreta e ampliaria o problema de volume.
- O acesso atual a targets e storages usa proprietário/grupo do KaxaFirme local. Algumas operações de escrita recebem apenas o ID e a permissão global, sem verificar a relação com o servidor. O novo fluxo tem de verificar ambos antes de enviar um pedido ao agente.

## Fonte de verdade

Cada agente v2 gera uma identidade de servidor estável, independente do ID que uma instalação KaxaFirme dá ao servidor. O agente é a fonte de verdade para:

1. targets, planos e respetivas revisões;
2. destinos de storage associados ao servidor e credenciais cifradas localmente;
3. jobs, progresso, histórico, manifestos e retenção;
4. erros produzidos por operações no servidor.

O KaxaFirme local guarda apenas a ligação SSH, permissões dos seus utilizadores, preferências de apresentação e um cache de leitura com prazo curto. Uma instalação aprovada que tenha acesso ao mesmo agente recebe a mesma lista. Todas as mutações usam revisão esperada para impedir que dois clientes sobrescrevam alterações simultâneas. O agente audita instalação e utilizador.

Uma falha de ligação ao agente apresenta o último estado conhecido como desatualizado; nunca transforma um cache local num novo agendamento. Erros da própria aplicação local continuam no KaxaFirme local, identificados como tal.

### Implementado nesta fase

#### Revisão de paridade e interface — código preparado para 2.12.4

Esta revisão do código não confirma atualização dos agentes em produção. O agente 2.12.4 persiste `backupScript` em targets e regras de planos e transmite o resultado diretamente do container para o destino, com compressão e SHA-256. São reutilizados os métodos e geradores de opções da interface local: dumps de uma ou todas as bases, apenas esquema, seleção de objetos PostgreSQL e MongoDB com oplog. A consistência e os requisitos de cada método continuam a depender do motor e da topologia. O script é passado como um argumento de `docker exec`, sem execução numa shell do host. O endpoint autenticado `GET /v2/backups/capabilities` anuncia o suporte; a interface exige atualização quando um agente antigo não suporta scripts, em vez de substituir a escolha pelo dump predefinido. As regras antigas sem script mantêm o comportamento anterior.

| Funcionalidade | Execução local | Agente autónomo 2.12.4 |
| --- | --- | --- |
| Volume Docker e exportação de container | Sim | Sim |
| Dumps lógicos PostgreSQL, MySQL e MongoDB | Sim | Sim, incluindo opções, scripts e seleção de objetos |
| Agendamento, edição, histórico, cancelamento e verificação | Sim | Sim, persistidos no servidor |
| Destinos MinIO/S3 | Sim | Sim; um destino por regra |
| Disco local e replicação para vários destinos por regra | Sim | Ainda não |
| pgBackRest e backups físicos | Sim | Ainda não |
| Snapshots de stacks/servidores | Sim | Ainda não |
| Restauro integrado | Conforme o tipo | Apenas volumes Docker para um volume novo |

A retenção passa a resolver o destino original de cada manifesto, mesmo depois de alterar o destino do target. Usa as mesmas proteções da eliminação manual para referências partilhadas e restauros em curso; o histórico importado e a última cópia continuam preservados. Um teste com um provider S3 simulado verifica o bucket original e a preservação dos ficheiros protegidos. Os testes de captura usam um executável Docker simulado e verificam argumentos, gzip e checksum; não constituem um ensaio de restauro de uma base de produção.

A interface partilha navegação, seletor de servidor, tipos de recurso e apresentação de tabelas entre backups, targets e destinos. A tradução deixa de converter “Destinos” em “Targets”. Os volumes apresentam resumo de utilização/tamanho medido e atalhos para backup instantâneo ou configuração. A navegação usa um único layout persistente e limita o fallback de carregamento ao conteúdo da página, conservando menu e cabeçalho; o cache de consultas tem uma validade predefinida de 30 segundos, respeitando as invalidações das mutações.

O agente v2 já tem tabelas SQLite próprias para storages, targets Docker, jobs e ficheiros; chave local para cifrar credenciais; revisão para evitar escrita concorrente; agendador próprio; captura de volume, upload para MinIO, verificação de tamanho e retenção que mantém a última cópia. Os novos endpoints `/v2/backups` são acessíveis por instalações aprovadas via túnel SSH e a API local faz a verificação de acesso ao servidor e da permissão antes de os expor em `/servers/:serverId/agent-backups`. A página Targets tem agora uma vista por agente para consultar e criar destinos e planos, testar o destino e iniciar um job. Um teste isolado capturou um volume de exemplo e confirmou o objeto num MinIO temporário. O agente também aceita novos planos com dumps lógicos PostgreSQL, MySQL e MongoDB por scripts fixos executados no respetivo container; os targets históricos mantêm o tipo `docker-volume`.

O ficheiro persistente `/data/backup-key` faz parte do estado do agente: sem ele não é possível decifrar as credenciais guardadas nem preservar o prefixo estável dos novos objetos. O backup do agente deve incluir `agent.db`, respetivos ficheiros WAL/SHM e `backup-key` numa cópia consistente.

Os dumps PostgreSQL usam `pg_dump`, que obtém uma vista consistente da base selecionada. O dump MySQL usa `--single-transaction`, apropriado para tabelas transacionais como InnoDB; outros motores exigem validação adicional. O `mongodump --archive` sem oplog não garante uma imagem única quando várias coleções mudam durante a captura; é necessário validar a topologia MongoDB e definir o método adequado antes de ativar esse plano. A captura e o upload passam diretamente por um pipe para o MinIO, com uma parte de 16 MiB, sem criar um arquivo temporário no disco do agente. O restauro automático de backups de **volumes Docker** cria um volume novo e verifica o tamanho e SHA-256 do objeto antes de o confirmar; não substitui volumes existentes. O pedido é assíncrono, persiste o estado e apresenta o nome do volume. Uma operação interrompida pelo reinício do agente fica marcada como tal, com o nome do volume temporário para inspeção manual. Ainda faltam restauro automático dos dumps lógicos, teste real de interrupção e o cutover. Os dados antigos da Brainsoft permanecem na base original. Não se deve ativar o mesmo plano em dois agendadores.

Um teste isolado iniciou PostgreSQL 15 com uma linha de exemplo, executou `CaptureDatabase` no agente e confirmou que o dump gzip incluía essa linha. O container e a área de trabalho temporária foram removidos. Ainda não foi feito um teste equivalente com MySQL ou MongoDB.

Outro teste isolado criou um volume de exemplo, fez o backup para um MinIO temporário, iniciou o restauro assíncrono pelo agente e verificou o conteúdo no **novo** volume. Um teste de checksum incorreto confirmou a remoção automática do volume temporário. Os containers, volumes e artefactos desses testes foram removidos. Na Credial, o agente restaurou a amostra histórica de MongoDB para `kxf-restore-f32c9c2dfe4f04a1ebe57cc5`: o arquivo tinha 256.034.693 bytes e o volume reconstruído 466.798.167 bytes. O volume temporário foi inspecionado por tamanho e removido após o ensaio. Isto comprova a extração e a verificação do arquivo, mas não um arranque funcional do MongoDB nem a consistência do snapshot enquanto a base estava ativa.

O fluxo por pipe passou também num teste com um volume de 20 MiB de dados não compressíveis: o objeto de 20.974.080 bytes foi enviado por multipart, restaurado e conferido num volume novo. Isto valida o caminho de upload sem staging local para um objeto maior que a parte configurada.

O agente passou a guardar erros operacionais num registo SQLite paginado, com deduplicação por origem/recurso/mensagem e retenção de 90 dias. Falhas dos backups autónomos, respostas HTTP 5xx e falhas selecionadas dos processos autónomos de segurança e limpeza entram nesse registo; a API verifica acesso ao servidor antes de o partilhar em `/servers/:serverId/agent-errors`. A página Erros tem uma vista por servidor carregada sob demanda e preserva a vista dos erros da instalação local. Ainda falta cobrir todas as fontes internas, migrar apenas erros antigos com origem comprovada e validar notificações e retenção em produção.

Na Credial, foi criada uma cópia consistente do volume persistente do agente em `kxf-credial-agent-before-backups-20261210`. O agente 2.12.1 recebeu o destino `MinIO credial`, apontado para o MinIO existente pela porta local 3154. As credenciais legadas foram decifradas apenas em memória e cifradas novamente pelo agente; ainda precisam de revisão de privilégios e eventual rotação. O teste de escrita, leitura e remoção de um objeto temporário passou. Os seis targets antigos da Credial, encontrados no PostgreSQL parado da Brainsoft, foram registados **desativados** com os seus IDs de origem. O agente validou por HEAD e tamanho os 42 objetos históricos antes de importar os respetivos manifestos. Cada target apresenta sete ficheiros importados, protegidos da retenção automática. A cópia temporária do PostgreSQL usada na auditoria foi removida; a base original não foi alterada. A verificação integral de todos os conteúdos e um restauro funcional ainda não foram concluídos. O target `cpanel_nginx-ui` refere um volume legado e não deve ser reativado; `cpanel_nginx-www` continua montado pelo nginx ativo e merece revalidação antes de ser ativado.

Uma amostra de backup da Credial (`credial-prod_mongo_data`, 256.034.693 bytes, 2026-12-04) foi descarregada para uma área temporária, conferida pelo tamanho e SHA-256 registados e aberta como TAR gzip com 71 entradas. O ficheiro temporário foi removido. O mesmo arquivo foi extraído pelo agente para um volume novo e temporário, depois removido. Isto confirma a integridade e a extração desse arquivo, mas não a consistência da base MongoDB nem um arranque funcional da base restaurada. Os restantes 41 objetos não tiveram o conteúdo integral verificado.

Foi criado na Credial o plano novo `credial-nginx-etc-v2` para o volume atual `nginx-etc`, com execução diária às 02:30 UTC e retenção de sete dias. O agente fez um backup manual de 7.475 bytes no MinIO, confirmou o manifesto, restaurou-o para um volume novo de 25.250 bytes e removeu o volume temporário. O plano ficou ativo no agente; o agendamento já não depende da aplicação KaxaFirme. O volume `cpanel_nginx-www` está montado no nginx, mas a medição atual devolveu 0 bytes; o plano histórico permanece desativado. Ainda falta um plano seguro para `ssl` e uma verificação dos dados de aplicação e bases de dados em execução.

O plano `credial-main-postgres-logical` usa o container ativo `credial-prod-postgres-1` e ficou ativo às 02:45 UTC, com retenção de sete dias. O primeiro dump tem 371.950.958 bytes comprimidos e 877.596.569 bytes de SQL; o objeto passou na conferência SHA-256/gzip. Um restauro isolado no PostgreSQL 12.22 confirmou 61 tabelas. A base Credial tem sete vistas materializadas: a ordem `REFRESH` emitida pelo `pg_dump` falha num restauro direto, porque uma vista depende de outra ainda não preenchida e uma função exige o `search_path` da aplicação. O ensaio repetido sem os `REFRESH` embutidos restaurou o esquema e os dados; seis vistas foram atualizadas na primeira passagem e a última na segunda, ficando zero por preencher. O container de ensaio foi removido. O plano antigo `credial-prod_pg_home` continua desativado para impedir a cópia não consistente de um volume PostgreSQL em execução.

Para restaurar esse dump numa **base nova e isolada** da mesma versão maior, depois de validar o tamanho e SHA-256 do objeto, definir as variáveis libpq (`PGHOST`, `PGPORT`, `PGUSER`, `PGDATABASE` e, quando aplicável, `PGPASSWORD`) e executar a partir da raiz deste repositório:

```bash
set -o pipefail
gzip -dc /caminho/para/credial-main-postgres-logical.sql.gz \
  | awk -f scripts/filter-pg-dump-matview-refresh.awk \
  | psql -v ON_ERROR_STOP=1 -f -
KXF_RESTORE_SEARCH_PATH=credial,public,rule,filter,pack_regras \
  scripts/refresh-postgres-materialized-views.sh
```

O filtro preserva integralmente os blocos `COPY` e remove apenas os comandos de atualização das vistas fora desses blocos. O segundo script tenta atualizar as vistas em passagens sucessivas e falha se nenhuma dependência avançar. Este procedimento foi testado com o backup real da Credial, mas ainda não está integrado no botão de restauro da interface; esse botão continua limitado a volumes Docker.

Na Brainsoft, uma cópia do volume persistente do agente foi guardada em `kxf-brainsoft-agent-before-backups-20261210`. Foram registados dez targets antigos **desativados**. Depois da autorização do utilizador, foi criado no MinIO local ativo o bucket `kaxafirme-agent-brainsoft` e uma credencial específica limitada por política a esse bucket. O destino `brainsoft-local-minio` usa `http://127.0.0.1:3154`, passou no teste de escrita/leitura/remoção e recebeu os dez targets, que continuam desativados. O antigo `MinIO a2` não estava acessível em `http://brainsoftstp.com:53154` porque esse nome resolve para `91.99.62.4`, onde a porta 53154 está fechada. O utilizador indicou o IP correto `85.187.128.8`: `http://85.187.128.8:53154` respondeu HTTP 200, aceitou as credenciais antigas no bucket `kaxafirme` e passou no teste de escrita/leitura/remoção do agente. O descritor `MinIO a2` foi atualizado para esse IP. A regra de importação foi corrigida para permitir que um ficheiro histórico mantenha o seu storage original mesmo quando o plano usa outro destino atualmente. Os 58 ficheiros antigos, somando cerca de 12 GB, foram importados por referência nos dez targets: cada objeto passou no HEAD e na comparação do tamanho, sem copiar ou apagar o conteúdo. Um objeto de 31.974.333 bytes passou também na comparação SHA-256 integral. **Os restantes 57 não tiveram o conteúdo integral descarregado**; os checksums guardados são os da base original. A base original permaneceu intacta e a cópia temporária do PostgreSQL usada na auditoria foi removida. Os targets continuam desativados até validar a estratégia de backup para cada volume. O objeto conferido por SHA-256 também foi restaurado pelo agente para um volume Docker novo e temporário; o job terminou com sucesso, o volume foi inspecionado e removido. Este ensaio não valida a aplicação dentro desse volume nem os outros 57 objetos. O MinIO ativo na Brainsoft (`http://91.99.62.4:3154`) era um serviço diferente e não continha os objetos antigos.

Em 2026-12-11 foi feita uma cópia consistente adicional do volume do agente em `kxf-brainsoft-agent-before-stack-links-20261211` (SQLite íntegro, dez targets, 58 ficheiros e `backup-key` preservada). A leitura isolada da base antiga confirmou que `stackName` estava vazio nos 17 targets. As etiquetas `com.docker.compose.project` dos dez volumes Brainsoft identificaram quatro stacks: `flocoto-dev` (1 target), `flocoto-prod` (4), `stp24-dev` (1) e `stp24-prod` (4). Esta associação foi gravada nos dez targets do agente 2.12.3. Todos continuam desativados e sem jobs novos; os 58 ficheiros importados mantêm-se. A nova lista de Targets apresenta stack, próxima execução, número de ficheiros, última cópia e estado da última execução. Os novos jobs guardam fase e bytes transferidos para acompanhamento no painel de operações.

A base antiga inclui ainda um target da Siage e sete ficheiros associados ao storage `MinIO siage`. Esta instalação KaxaFirme não tem uma ligação registada ao servidor Siage; portanto, nenhum recurso foi escrito num agente da Siage. É preciso estabelecer e aprovar essa ligação antes de migrar o target para o servidor correto.

## Storages e MinIO partilhados

Um storage pode ser atribuído a vários servidores. Cada agente guarda apenas o descritor, o bucket/prefixo e uma credencial com o menor âmbito possível para o seu servidor. O mesmo MinIO pode ser usado por vários agentes sem tornar a disponibilidade de um agente dependente de outro. O prefixo do objeto inclui a identidade estável do servidor e do target para evitar colisões. A interface mostra a associação por servidor e nunca devolve chaves secretas após a criação.

Os containers MinIO existentes não devem ser parados ou recriados para importar um destino. A descoberta lê nome, rede e volumes; a importação só ativa o destino depois de testar conectividade e permissão de escrita/leitura com um objeto temporário eliminado em seguida. Credenciais de root não devem ser copiadas automaticamente de variáveis de ambiente de containers.

## Execução autónoma

- Um único agendador no agente, com bloqueio persistente por target, deduplicação por janela agendada e recuperação de jobs interrompidos após reinício.
- Captura por streaming no próprio servidor com limite de concorrência, verificação de espaço livre, SHA-256 e upload multipart para S3/MinIO. O manifesto é confirmado somente depois do upload e de uma verificação de leitura.
- Retenção só elimina objetos depois de confirmar que não são a última réplica válida. Cancelamento, timeouts e progresso ficam persistidos no agente. O limite padrão deve ser conservador por servidor, sem permitir que vários clientes dupliquem o trabalho.
- O agente não precisa de KaxaFirme, Redis ou PostgreSQL em execução para executar o plano. Um cliente ligado apenas consulta o estado e envia alterações autorizadas.

## Migração sem duplicar jobs

1. Fazer inventário de targets, planos, storages e backups das bases existentes e dos agentes. Validar ownership, credenciais, buckets, volumes e integridade dos manifestos. Produzir pré-visualização por servidor, incluindo itens que não podem ser importados.
2. Criar no agente os recursos importados **desativados** e com IDs de origem/idempotência. Não transferir passwords em respostas ou logs. Fazer backup do SQLite do agente e da base de origem.
3. Testar conexão, permissões, captura e restauro de um artefacto de teste sem eliminar backups antigos.
4. Ativar o plano no agente e desativar o agendador central do mesmo target numa transição controlada. Nunca manter os dois agendadores ativos para o mesmo target. Guardar um checkpoint de cutover e permitir rollback explícito.
5. Importar histórico por referência, preservando bucket, chave, checksum e origem. Só mover objetos se a verificação de integridade exigir; nunca apagar a origem durante a migração.

O target local atual pode continuar no executor antigo até passar por este fluxo. Os targets Credial devem ser importados para o agente da Credial, mesmo tendo origem no PostgreSQL da Brainsoft. O MinIO ativo da Credial pode ser reutilizado depois de validar buckets e credenciais; a presença do container, por si só, não cria um plano. Os targets da Siage também precisam de destino próprio antes de qualquer cutover.

## Erros e desempenho

O agente regista erros do servidor com ID, origem, severidade, fingerprint, contagem, primeira/última ocorrência e IDs de recurso. Uma janela de deduplicação reduz repetições; índices por data/severidade e paginação impedem leituras ilimitadas. Retenção local e limites de tamanho preservam o disco. A API local agrega por servidor apenas quando a página é aberta e pode subscrever eventos incrementais; não consulta todos os servidores a cada pedido.

As páginas da interface passaram a ser carregadas por rota. No build de produção local, o JavaScript inicial diminuiu de cerca de 3,94 MB para 1,85 MB, sem incluir o CSS; o frontend atualizado ficou saudável após a implantação local. O núcleo e os catálogos ainda produzem um chunk acima de 500 kB, pelo que esta redução não encerra a análise de desempenho em redes lentas.

Alertas por email/WhatsApp precisam de limite por fingerprint e estado de entrega. Falhas de entrega não podem produzir uma nova tentativa sem limite nem milhares de `SystemError` idênticos. Erros da própria API continuam locais; erros de backup, segurança, limpeza e Docker pertencem ao agente que os observou.

## Critérios de validação

- Criar um plano no servidor A por um KaxaFirme e vê-lo noutro KaxaFirme aprovado, sem expor segredos; um utilizador sem acesso ao servidor não o vê nem o altera.
- Desligar o KaxaFirme e confirmar que o agente executa o backup, envia o objeto, persiste o manifesto e aplica retenção sem perder a última réplica.
- Reiniciar o agente durante um job, recuperar o estado sem duplicar o backup e manter o histórico visível.
- Reutilizar um MinIO em dois servidores com credenciais e prefixos separados; falha de um servidor não interrompe o outro.
- Migrar um target existente em simulação e depois em cutover, comprovando que só um agendador fica ativo e que os backups antigos continuam restauráveis.
- Verificar paginação, deduplicação, limites de concorrência, espaço livre e ausência de segredos em respostas, logs e alertas.

## Seleção de executor e destinos nos formulários

Os formulários de targets e planos passam a distinguir **agente executor** e **agente que tem a configuração do storage**. Na gestão de uma stack, a execução pode ficar nesta instalação ou no agente do próprio servidor da stack. A execução local continua a depender do KaxaFirme e do seu worker; um plano remoto fica no SQLite do agente, com as regras e agendas, e não precisa desta instalação ligada para executar.

O seletor de destinos permite consultar os storages de cada servidor autorizado. Ao guardar, a API verifica o acesso ao servidor de origem e ao executor e prepara o descritor no executor. As credenciais passam apenas pela ligação autenticada entre a API e os agentes e são cifradas novamente no destino; a resposta ao navegador contém apenas o ID preparado. Quando o storage é do próprio agente, a configuração existente é reutilizada. Endpoints de loopback de outro servidor são convertidos para o host desse servidor e testados a partir do executor. O endpoint e a porta têm de estar acessíveis pelo executor; copiar um descritor não cria conectividade de rede nem torna um MinIO local disponível com a instalação desligada.

Os planos autónomos são gravados por uma transação SQLite em `/v2/backups/plans`, com revisão para alterações concorrentes. As regras suportadas são volumes Docker, exportação de containers e dumps lógicos predefinidos PostgreSQL, MySQL e MongoDB, com um destino por regra. Scripts personalizados foram acrescentados em 2.12.4, pgBackRest em 2.12.9 e backups físicos e snapshots de stacks em 2.12.10; os métodos escolhidos não são convertidos silenciosamente. Na interface, a retenção do executor local mantém a contagem de versões; no agente autónomo mantém o número de dias. Remover uma regra ou um plano autónomo desativa os targets retirados e preserva o histórico para gestão explícita.

Storage, tabelas de targets e backups, menus de ações, estrutura do assistente de targets e campos de política usam componentes comuns nas duas vistas. A gestão externa inclui edição com conservação de credenciais, testes, gestão de ficheiros, cancelamento, download, partilha temporária, verificação de integridade e remoção com confirmação. A remoção de um storage ou target com ficheiros associados é recusada até resolver essas associações.

Esta implementação foi verificada por testes da interface e do encaminhamento para o executor, testes da ponte de API com controlo de acesso e testes do registo SQLite com deteção de corridas. Não corresponde, por si só, a uma atualização dos agentes ou a um ensaio de backup em produção.
