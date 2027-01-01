# Inventário: área stacks

Caminhos relativos a `services/app/src`. Ids entre crases remetem para `forms/stacks.js`. Fonte: só código (a aplicação não foi corrida).

## `/stacks` (pages/Stacks.tsx, permissão STACKS_VIEW)
Pergunta: que stacks existem, como estão e o que posso fazer a cada uma?

**Mostra**
- Título "Stacks Docker" / "Lista direta para operar, filtrar e abrir a gestão detalhada de cada stack."
- Painel "Informações": Stacks, Containers, Volumes, Espaço conhecido; Stacks, Ativas, Origem Git, Protegidas; "Prontas para operar", "Precisam de protecao", "Paradas".
- Colunas: caixa; Stack (nome, estado running/partial/stopped, origem incl. "Portainer · Git/Template/Editor/Upload", actividade "Deploy em curso · n%"/"Ver progresso", repositório, "Atualizada em"); Servidor; Stage / Versão (+"Definir"); Recursos (containers, volumes, total/imagens/volumes ou "Tamanho a aguardar medição"); Portas (2 + "+N"); Protecao (x/y, %, barra); Acoes.
- Paginação (10). Vazio: "Nenhuma stack encontrada" / "Ajuste os filtros ou adicione uma stack Git/Compose." + "Nova Stack".
- Âmbito pelo seletor global de ambiente ("Alterar ambiente", "Procurar ambiente", "Expandir todos"/"Recolher todos", árvore, "Gerir ambientes" com SETTINGS_MANAGE).

**Permite**
- Pesquisa "Procurar stack, repo, container ou volume..." (também stage/versão). Filtros: Estado, Origem (Git/Portainer/Compose/Manual), Servidor, Stage (+Sem stage).
- Topo: Sync; Importar stack (STACKS_MANAGE + SERVERS_VIEW) `stack-import`; Nova `stack-new`.
- Linha: play/stop (sem confirmação), "Gerir", ⋮: Ver Compose (MANAGE), Editar `stack-new` (modo edição), Sincronizar, Migrar de ambiente (MANAGE) `stack-move-env`, Duplicar `stack-duplicate`, Criar snapshot (MANAGE) `snapshot-create`, Retomar duplicação `stack-resume-duplicate`, Aplicar ficheiros da pasta (stack local) `stack-apply-files`, Converter (manual) `stack-convert`, Backup imediato (fluxo de backups), Down `stack-down`, Desvincular `stack-unlink`.
- Massa ("N stacks selecionadas"): Limpar, Migrar ambiente `stacks-bulk-move-env`, Iniciar, Parar `stack-stop-bulk`, Down `stack-down` + `stack-down-data-confirm`, Desvincular `stack-unlink-bulk`. Protegidas não se marcam individualmente.
- Sem permissão verificada na interface: Editar, Sincronizar, Duplicar, Iniciar, Parar, Down, Desvincular.

**Formulários e janelas:** os acima, mais Ver Compose (só leitura: "Resolver imports", "Expandir variáveis" com aviso de segredos, Ctrl+clique abre imports, separadores por ficheiro, "Copiar"), `snapshot-import`, `snapshot-delete`.

**Custa hoje**
- Oito colunas largas; quase tudo o que não é ligar/parar está escondido no ⋮ (até 12 entradas).
- A caixa de cabeçalho seleciona todas as filtradas, em todas as páginas, incluindo protegidas que não se marcam à mão.
- Parar uma stack não pede confirmação; Down só dos serviços obriga a escrever o nome.

## `/stacks/:stackId` (pages/StackDetails.tsx, STACKS_VIEW)
Pergunta: esta stack está bem, protegida e atualizada, e como a altero?

**Mostra**
- Cabeçalho: voltar, nome, seletor "Alternar de stack" ("Pesquisar stacks..."), estado, "Ver progresso", origem, stage, versão, "Atualização disponível X"/"a aguardar imagens (n/m)", "Definir stage e versão", servidor, N containers, N volumes, tamanho, "Atualizada em".
- Cartões: Origem (tipo, "Alterar branch" em Git não protegido com MANAGE, branch/tag, até 4 ficheiros Compose, commit, repositório); "Cobertura de protecao"; "Espaço Docker" (imagens, volumes, escrita).
- Barra "Operações" acima dos separadores ("Selecione containers e volumes abaixo").
- Separadores (abre em Visão geral; não fica no URL): Visão geral, Containers(n), Volumes(n), Imagens(n), Redes(n), Domínios(n), Infraestrutura, CI/CD (MANAGE), Backups(n), Planos de backup(n).
- "Stack não encontrada." + "Voltar para Stacks" (também enquanto a lista carrega).

**Visão geral (StackOverview):** estado, "x/y containers em execução" com barra por container, origem, ambiente, servidor, Protegido, ID copiável; contadores Containers, Volumes, Imagens/redes, Espaço Docker ("Medido em"); "Repositório e deploy" (repositório, branch/tag, commit copiável, tags, Importada de, ficheiros, utilizador, último backup); Containers (estado, portas, Saúde + mensagem); Recursos (imagens, redes, volumes); Variáveis de ambiente (pesquisa, Mostrar/Ocultar segredos, copiar).

**Containers:** pesquisa "Pesquisar containers..." + Limpar. Colunas: caixa; Nome (tipo, serviço, "N redes", "N volumes", "N domínios", "N planos", imagem · id); Estado (running, concluído, erro, pendente, exited, created, paused, restarting, removing, dead, unknown); Portas; Uso em tempo real; Tamanho (escrita + rootfs); ⋮:
- Backup e dados: Configurar/Editar backup; Restaurar backup… `container-restore` (desativado se protegida); Descarregar dados… (bases de dados) `database-download`; Publicar domínios… (SERVERS_MANAGE, wnet + porta TCP) `domain-publish`; Criar imagem… `image-create`.
- Diagnóstico: Estatísticas (CPU, memória, rede, disco, processos; 5/10/30 s); Inspecionar (só leitura); Ver logs (separadores Logs/Terminal; "Filtrar logs...", Pausar/Auto, seguir, quebra de linha, atualizar, descarregar).
- Imagem: Pull; Pull e recriar `containers-pull-recreate`. Classificação: container e imagem `classify`.
- Emblemas: porta abre `port-publish`; redes `network-connect`/`network-disconnect`; volumes: Explorar (área recursos), Backup, Limpar dados `volume-clear`; domínios: lista de links; planos: lista com "Editar plano".
- Barra Operações: Start, Stop, Restart, Pull e recriar, Mais (Recriar, Resume, Pause, Kill, Remove) `containers-action` / `resources-remove`, Backup (seleção mista).

**Volumes:** caixa, Nome, Tamanho, Protecao ("Protegido" + nome e cron), ações: Configurar/Editar backup, Restaurar `volume-restore` + `volume-restore-confirm`, Explorar, Classificar.

**Imagens (StackImages):** imagem, tipo, serviço, container, id; "Verificar atualizações"; linha: Inspecionar (camadas), Classificar, Verificar atualização, Pull, Pull e recriar (stack gerida) `image-pull-recreate`.

**Redes:** por rede, containers, serviço, aliases, IP; "Ligar a uma rede", Editar aliases, Desligar (escondidos em stack protegida). Nota: ao recriar volta ao Compose.

**Domínios:** por serviço: nome, estado (Publicado, Em publicação, Falhou, Substituída), SSL, HTTPS obrigatório, publish.template, links, erro; Publicar domínio (SERVERS_MANAGE) `domain-publish`, `domain-publish-template`, `domain-publish-auto`; Editar, Retomar / "Verificar e retomar" `domain-replace`, Remover `domain-remove`; "Sites existentes no nginx" com "Associar" (sem confirmação).

**Infraestrutura:** serviços partilháveis, consumidores, bloqueios, avisos; `stack-infra-migrate`, `stack-infra-migrate-confirm`, `shared-service-new`; link "Gerir serviços partilhados".

**CI/CD:** `stack-cicd-enable`, `stack-cicd-settings`, `stack-cicd-disable`, `stack-cicd-rotate`; execução abre janela só leitura (estado, gatilho, commit, início/fim, registo).

**Backups:** "Backups da stack": Ficheiro, Target, Data, Tamanho, paginação. Só leitura.

**Planos de backup:** cartões (nome, descrição · cron, ativo/inativo, regras com versões/compressão/armazenamentos); "Criar plano", "Editar plano" (assistente da área backups), "Remover" `stack-backup-plan-remove`.

**Botões e menu do cabeçalho:** Ambientes (stacks relacionadas) `stack-relate`; Atualizar `stack-update`; Aplicar (local) `stack-apply-files`; Sync; Backup; Parar/Iniciar (sem confirmação); ⋮: Ver Compose, Editar `stack-new`/`stack-edit-footer`, Migrar de ambiente, Duplicar, Criar snapshot, Converter, Concluir migração do Portainer `portainer-finish`, Down, Desvincular. Stage/versão `stack-identity`; Alterar branch `stack-switch-branch`.

**Assistentes de variáveis** (dentro de Nova/Editar/Atualizar/Duplicar): `env-diff`, `env-paste`, template, segredos, geração por comando; revisão "Alterações nas variáveis".

**Custa hoje**
- Iniciar/parar/reiniciar um container exige marcar a caixa e usar a barra acima dos separadores, longe da linha, visível também em separadores onde nada se seleciona, e com rótulos em inglês (Start, Stop, Kill, Remove).
- Seis caminhos parecidos para aplicar mudanças (Editar, Atualizar, Aplicar, Sync, Alterar branch, CI/CD) sem explicação de qual usar; mudar uma variável passa por um assistente de 4 passos.
- A cobertura do cabeçalho e a da lista são calculadas por lógicas diferentes e podem não coincidir; o separador aberto perde-se ao recarregar.

## `/servers/:serverId/projects/:project` (pages/DiscoveredStackDetails.tsx, SERVERS_VIEW)
Pergunta: o que é este projeto Compose que o KaxaFirme não gere?
**Mostra:** migalha do servidor, "Stack não gerida", projeto, "N / M em execução", aviso; Containers, Volumes, Redes, Imagens; vazio "Não foram encontrados containers do projeto...".
**Permite:** navegar; abrir a stack se já estiver registada. Só leitura.
**Custa hoje:** não há "Importar" na própria página; é preciso voltar a Stacks e procurar no diálogo de importação.

## `env-resolver.html` (env-resolver/EnvResolver.tsx; página autónoma aberta por `kxf env resolve`)
Pergunta: que valores leva o `.env.<stage>` desta pasta local?
**Mostra:** nome do projeto e pasta, PT/EN, botões de stage (ficheiro existe ou vai ser criado), formulário do template por grupos, "Variáveis fora do template", contagem "por configurar".
**Permite:** escolher stage, colar bloco, procurar, marcar segredos, gerar/regenerar, "Rever alterações", gravar, cancelar/fechar. `env-resolver`, `env-resolver-save`.
**Custa hoje:** revisão substitui o formulário inteiro (ida e volta para corrigir); o visual e o fluxo diferem dos passos de variáveis da aplicação.

## Janelas globais
- **Painel "Operações" (OperationsFeedback):** flutuante, arrastável, recolhível, "Repor posição", "Limpar"; por operação: estado, fase, tamanho, velocidade, tempos, progresso, registo, copiar detalhes, ocultar/remover, "Cancelar duplicação" (sem confirmação). Sucessos saem sozinhos.
- **Notificações (NotificationCenter):** pedidos de acesso ao agente e logins SSH (SERVERS_VIEW, levam ao servidor), 5 últimos jobs de backup; botão "Ver todos os alertas".
- **Custa hoje:** "Ver todos os alertas" não faz nada; o ponto vermelho aparece sempre que exista qualquer job; o painel flutua por cima dos diálogos e pode tapar botões.

## Problemas transversais dos formulários
- Down com dados: três janelas seguidas, duas com texto a escrever e contagens de 10 s.
- `stack-new` e `stack-duplicate` (até 8 passos) vivem em modais sem rascunho nem aviso ao fechar; Duplicar usa letra de 9 a 11 px em listas com altura limitada.
- "Guardar stack" cria e arranca logo o deploy; o rótulo não o diz.
- Textos sem acentos (Protecao, Acoes, Variaveis, Avancado, Repositorio, "sera usada") e mistura de inglês e português.

## Não confirmado
- Comportamento em execução e permissões impostas pelo servidor.
- TargetDialog e ContainerLogsDialog montados em Stacks.tsx estão sem gatilho visível (`handleEditBackup` não é usado; logs idem).
- Conteúdo exato de InspectViewer, dos seletores de restauro ao vivo/ficheiro e das opções de dump (resumidos).
- `env-resolver/` não é rota da aplicação (build própria); `EnvEditor.tsx` parece sem uso.
- `PublishImageDialog` não é aberto por estas páginas (deixado à área de recursos); `portainer-adopt` abre-se nas definições (pode duplicar com essa área).
