// Inventário de formulários, diálogos e confirmações da área "stacks". Valores de exemplo inventados.
(() => {
const f = (id, label, type, extra = {}) => ({ id, label, type, ...extra });
const info = (id, value, extra = {}) => f(id, '', 'info', { value, ...extra });
const step = (title, fields) => ({ title, fields });
const typed = (value, label = 'Para confirmar, escreva ' + value) => f('typed', label, 'text', { req: true, value: '', hint: 'Texto exigido: ' + value + ' (botões copiar/colar)' });
const ctx = (v = 'Servidor: srv-exemplo · Stack: loja-api') => info('context', v);
const form = (title, src, page, layout, submit, steps, extra = {}) => ({ title, src, page, group: 'Stacks', layout, submit, danger: false, steps, ...extra });
const confirm = (title, src, page, submit, intro, fields, extra = {}) => form(title, src, page, 'confirm', submit, [step('Confirmar', fields)], { intro, ...extra });
const envFields = (p = '') => [
  f(p + 'envMode', 'Modo de edição das variáveis', 'choice', { options: ['Normal', 'Avancado'], value: 'Normal' }),
  f(p + 'envSearch', 'Procurar variável', 'text'),
  f(p + 'env', 'Variáveis (CHAVE / valor / marca de segredo)', 'env', { when: [p + 'envMode', 'Normal'], value: [['APP_ENV', 'production'], ['DB_PASSWORD', '••••••']], hint: 'Por variável: revelar, marcar como segredo, gerar valor (Senha alfanumérica, Hexadecimal, Base64 URL, UUID v4), gerar por comando, remover. "Adicionar variavel".' }),
  f(p + 'envCommand', 'Comando para gerar o valor de uma variável', 'text', { adv: true, value: 'openssl rand -hex 32', hint: 'Botão "Gerar": o comando é executado no servidor do KaxaFirme a pedido' }),
  f(p + 'envText', 'Variáveis (NOME=valor por linha)', 'code', { when: [p + 'envMode', 'Avancado'], value: 'APP_ENV=production', hint: 'Valores visíveis. "Gerar valores dos comandos", "Identificar segredos e gerar valores".' }),
];
const templateFields = () => [
  f('templateGuide', 'Descarregar normas do .env.template', 'info', { value: 'Ligação de descarga' }),
  f('templateFile', 'Carregar .env.template', 'file', { hint: 'Até 1 MB; "Remover template"' }),
  f('templatePlacement', 'Posição das variáveis por configurar', 'choice', { options: ['Por configurar no topo', 'Manter nos grupos'], value: 'Por configurar no topo', hint: 'Grupos recolhíveis; "Expandir todos"/"Recolher todos"' }),
  f('templateFree', 'Edição livre (em vez do formulário do template)', 'switch', { value: false, adv: true }),
  f('templateChoice', 'Variável com opções do template', 'select', { options: ['Selecione uma opção', 'opção A', 'opção B'], value: 'opção A', hint: 'Escolha única ou múltipla, com "Descrição das opções"' }),
  f('templateImmutable', 'Variável @immutable', 'text', { value: '••••••', adv: true, hint: 'Fechada depois de definida; abrir/gerar novo valor mostra aviso' }),
  f('templateComputed', 'Variável @interpolate', 'text', { value: 'https://app.example.com', adv: true, hint: '"Repor valor calculado", "Manter valor anterior", lista "Valores anteriores"' }),
  f('templateOutside', 'Variáveis fora do template', 'env', { value: [['EXTRA', '1']] }),
];
const infraFields = () => [
  f('infra', 'Onde corre cada serviço', 'list', { columns: ['Serviço', 'Usado por', 'Onde corre'], value: [['db (PostgreSQL 16)', 'api', 'Isolado, só desta stack']], hint: 'Opções: Isolado, só desta stack / Partilhado: <nome> (estado) / Criar um novo para partilhar... (abre shared-service-new)' }),
];
const interruption = (p, when) => f(p, 'Durante a cópia dos dados', 'choice', { options: ['Sem interrupção', 'Interromper a stack', 'Interromper todos os serviços'], value: 'Interromper a stack', ...(when ? { when } : {}) });
const accounts = () => [
  f('gitAccount', 'Conta Git', 'select', { options: ['Sem login Git', 'conta-exemplo'], value: 'Sem login Git' }),
  f('repoMode', 'Modalidade do repositório', 'choice', { options: ['Selecionar repositório da conta', 'Outro repositório (URL)'], value: 'Outro repositório (URL)' }),
  f('repository', 'Repositório', 'picker', { options: ['org/loja-api', 'org/site'], when: ['repoMode', 'Selecionar repositório da conta'] }),
  f('repoUrl', 'URL do repositorio', 'url', { req: true, value: 'https://git.example.com/org/loja-api.git', when: ['repoMode', 'Outro repositório (URL)'], hint: 'Botão "Hidratar"' }),
];

Object.assign(window.FORMS ||= {}, {
  'stack-new': form('Nova Stack', 'StackDialog.tsx', 'stacks', 'steps', 'Guardar stack', [
    step('Básico', [
      f('environment', 'Ambiente', 'picker', { options: ['Produção', 'Testes'], value: 'Produção', hint: 'só em criação' }),
      f('name', 'Nome', 'text', { req: true, value: 'ex-minha-api-prod' }),
      f('server', 'Servidor', 'select', { req: true, options: ['srv-exemplo (192.0.2.10)'] }),
      f('origin', 'Origem', 'choice', { options: ['Git', 'Compose YAML', 'Plain editor', 'Projeto comprimido'], value: 'Git', hint: 'Em edição só "Git repository" / "docker-compose.yml"' }),
    ]),
    step('Origem', [
      ...accounts(),
      f('branch', 'Branch ou tag', 'picker', { options: ['main', 'v1.2.0'], value: 'main', when: ['origin', 'Git'], hint: 'Separadores Branches/Tags; "Digitar manualmente"/"Escolher da lista"' }),
      f('dockerHub', 'Conta Docker Hub', 'select', { options: ['Sem login Docker Hub', 'conta-exemplo'], value: 'Sem login Docker Hub' }),
      f('readRepo', 'Ler repositório', 'info', { value: 'Botão obrigatório antes de escolher os ficheiros; depois "Ler novamente"', when: ['origin', 'Git'] }),
      f('composePaths', 'Ficheiros Compose', 'list', { columns: ['Caminho'], value: [['docker-compose.yml']], when: ['origin', 'Git'], hint: '"Adicionar ficheiro", remover, ordem usada no deploy; aviso "Não encontrado no repositório lido"' }),
      f('archive', 'Carregar projeto', 'file', { when: ['origin', 'Projeto comprimido'], hint: '.zip .tar .tar.gz .tgz .gz .rar .7z .tar.bz2 .tar.xz; Até 256 MB' }),
      f('archiveCompose', 'Ficheiro Compose', 'select', { options: ['docker-compose.yml'], when: ['origin', 'Projeto comprimido'] }),
      f('composeFile', 'Upload compose', 'file', { when: ['origin', 'Compose YAML'], hint: '.yml .yaml' }),
      f('composeContent', 'docker-compose.yml', 'code', { value: 'services:\n  app:\n    image: nginx:alpine', when: ['origin', ['Compose YAML', 'Plain editor', 'Projeto comprimido']] }),
    ]),
    step('Variáveis', [
      f('stage', 'Stage', 'select', { req: true, options: ['prod', 'test', 'dev'], hint: 'só fontes não Git' }),
      f('version', 'Versão', 'text', { req: true, value: '1.0.0', hint: 'só fontes não Git' }),
      ...templateFields(),
      f('envDiff', 'Env diff', 'info', { value: 'Abre env-diff' }),
      f('envPaste', 'Colar bloco de variáveis', 'info', { value: 'Abre env-paste' }),
      ...envFields(),
    ]),
    step('Infraestrutura', [info('infraHint', 'Passo só quando o Compose tem serviços partilháveis'), ...infraFields()]),
    step('Resumo', [f('summary', 'Resumo da nova stack', 'preview', { value: 'Nome, Servidor, Ambiente, Stage e versão, Serviços partilhados, Origem, nomes das variáveis (valores ocultos)' })]),
  ], { edit: true, intro: 'Em edição ("Editar Stack"): passos Stack, Origem, Variáveis, Revisão; rodapé com Pull Git, Pull Images, "Guardar sem aplicar", "Guardar e aplicar"/"Guardar e iniciar". Criar arranca sempre o deploy.' }),

  'stack-edit-footer': form('Editar Stack: revisão e aplicação', 'StackDialog.tsx', 'stack-details', 'dialog', 'Guardar e aplicar', [step('Revisão', [
    f('review', 'Alterações nas variáveis', 'preview', { value: '+ NOVA  ~ ALTERADA  - REMOVIDA (segredos ocultos)' }),
    info('pending', 'Alterações por aplicar: só afetam os containers depois de aplicar a stack.'),
    f('pullGit', 'Pull Git', 'switch', { value: false }),
    f('pullImages', 'Pull Images', 'switch', { value: false }),
    f('saveOnly', 'Guardar sem aplicar', 'info', { value: 'Segundo botão de submissão ("Guardar" / "Guardar sem aplicar")' }),
    f('progress', 'Progresso', 'preview', { value: 'Git pull · Variáveis · Download das imagens · Redeploy' }),
  ])]),

  'stack-update': form('Atualizar stack', 'StackDialog.tsx', 'stack-details', 'steps', 'Atualizar', [
    step('Atualização', [
      f('git', 'Git', 'switch', { value: true, hint: 'Atualizar o repositório na branch da stack.' }),
      f('image', 'Imagem', 'switch', { value: true, hint: 'Puxar as imagens definidas no Compose.' }),
      f('redeploy', 'Redeploy', 'switch', { value: true, hint: 'Aplicar agora aos containers. Aviso quando desligado' }),
      f('gitProgress', 'Progresso do Git', 'preview', { value: 'Contactar o agente · Preparar · Verificar remoto · Descarregar · Posicionar na branch · Limpar · Variáveis' }),
    ]),
    step('Variáveis', [info('skip', 'Passo saltado se as variáveis não forem revistas'), ...templateFields(), ...envFields()]),
    step('Revisão', [f('review', 'Git / Imagem / Redeploy e alterações nas variáveis', 'preview', { value: 'Git: Atualizado · Imagem: Atualizar · Redeploy: Aplicar agora' })]),
  ], { intro: 'Botão final "Atualizar" ou "Guardar variáveis".' }),

  'env-diff': form('Env diff', 'EnvDiffDialog.tsx', 'stack-details', 'dialog', 'Aplicar selecionadas', [step('Comparar', [
    f('text', 'Bloco .env a comparar', 'code', { value: 'APP_ENV=production' }),
    f('pick', 'Novas / Alteradas / Removidas', 'multi', { options: ['+ NOVA', '~ ALTERADA', '- REMOVIDA'], hint: '"Selecionar todas" / "Limpar seleção"' }),
    f('reveal', 'Revelar valores', 'switch', { value: false }),
  ])]),

  'env-paste': form('Colar bloco de variáveis', 'EnvPasteBlock.tsx', 'stack-details', 'dialog', 'Analisar e aplicar', [step('Colar', [
    f('text', 'Bloco de variáveis', 'code', { value: 'APP_ENV=production' }),
    f('decide', 'Alterações propostas', 'list', { columns: ['Variável', 'Aceitar / Descartar'], value: [['APP_ENV', 'Aceitar']], hint: '"Aceitar todas", "Remover obsoletas"' }),
  ])]),

  'stack-identity': form('Stage e versão', 'StackIdentityDialog.tsx', 'stack-details', 'dialog', 'Guardar sem redeploy', [step('Identificação', [
    f('stage', 'Stage', 'select', { options: ['prod', 'test', 'dev'], value: 'prod' }),
    f('version', 'Versão', 'text', { value: '1.0.0' }),
  ])], { intro: 'Não há redeploy nem paragem dos serviços.' }),

  'stack-switch-branch': form('Alterar branch', 'SwitchStackBranchDialog.tsx', 'stack-details', 'steps', 'Alterar e fazer deploy', [
    step('Branch', [info('current', 'Branch configurada: main'), f('search', 'Procurar branch', 'text'), f('branch', 'Nova branch', 'picker', { req: true, options: ['develop', 'release'] }), info('warn', 'Aviso sobre o deploy da nova branch; botão "Continuar"')]),
    step('Deploy', [...envFields(), f('composePaths', 'Ficheiros Compose (um por linha)', 'textarea', { req: true, value: 'docker-compose.yml' })]),
  ]),

  'stack-apply-files': confirm('Aplicar os ficheiros da pasta?', 'pages/StackDetails.tsx', 'stack-details', 'Aplicar', 'Lê o Compose e as variáveis na pasta onde a stack foi levantada e recria só os containers que mudaram. Volumes e imagens existentes ficam.', [ctx()]),

  'stack-unlink': confirm('Desvincular stack?', 'pages/StackDetails.tsx, pages/Stacks.tsx', 'stack-details', 'Desvincular stack', 'A stack é desvinculada do KaxaFirme. Containers, redes e volumes no Docker não são alterados.', [ctx(), typed('loja-api')]),

  'stack-unlink-bulk': confirm('Desvincular stacks selecionadas', 'pages/Stacks.tsx', 'stacks', 'Desvincular', 'Variante em massa da desvinculação.', [info('list', 'loja-api, site'), typed('Confirmo desvincular as stacks loja-api, site.')]),

  'stack-stop-bulk': confirm('Parar stacks selecionadas?', 'pages/Stacks.tsx', 'stacks', 'Parar', 'Só a paragem em massa pede confirmação; Iniciar e a paragem individual não.', [info('list', 'loja-api, site')]),

  'stack-down': form('Down da stack?', 'StackDownDialog.tsx', 'stack-details', 'dialog', 'Down', [step('Down', [
    f('mode', 'O que remover', 'choice', { options: ['Só os serviços', 'Serviços e dados'], value: 'Só os serviços', hint: '"Serviços e dados" tem contagem de 10 s' }),
    f('unlink', 'Desvincular também do KaxaFirme', 'switch', { value: false }),
    f('typed', 'Para confirmar, escreva', 'textarea', { req: true, value: '', hint: 'Nome da stack, ou em massa "Confirmo remover as stacks a, b[ e os seus dados]."' }),
  ])], { danger: true, intro: 'O botão muda: Down / Down e desvincular / Down e apagar dados / Remover e apagar dados.' }),

  'stack-down-data-confirm': form('Down com dados: duas confirmações adicionais', 'hooks/use-confirm-action.tsx, pages/StackDetails.tsx', 'stack-details', 'confirm', 'Apagar dados', [
    step('Confirmação 1', [ctx(), typed('loja-api (em massa: CONFIRMAR)'), info('wait', 'Contagem de 10 s')]),
    step('Última confirmação: os dados serão perdidos', [info('text', 'Os dados dos volumes afetados não podem ser recuperados.'), f('typed2', 'Escreva CONFIRMAR', 'text', { req: true }), info('wait2', 'Nova contagem de 10 s')]),
  ], { danger: true }),

  'stack-duplicate': form('Duplicar stack', 'DuplicateStackDialog.tsx', 'stacks', 'steps', 'Duplicar stack', [
    step('Básico', [
      info('origin', 'Origem Portainer / Compose gerado automaticamente a partir dos containers; variante "Duplicar a partir de um snapshot"'),
      f('captureFs', 'Capturar alterações do sistema de ficheiros', 'switch', { value: false, adv: true }),
      f('environment', 'Ambiente', 'picker', { options: ['Produção', 'Testes'] }),
      f('name', 'Nome', 'text', { req: true, value: 'loja-api-copia' }),
      f('server', 'Servidor de destino', 'select', { req: true, options: ['srv-exemplo (192.0.2.10)', 'srv-dois (192.0.2.11)'] }),
      f('repoUrl', 'URL do repositório', 'url', { value: 'https://git.example.com/org/loja-api.git', hint: 'Botão "Aplicar"; só Git' }),
      f('versionMode', 'Versão', 'choice', { options: ['Afixada', 'Mais recente', 'Commit', 'Tag'], value: 'Afixada' }),
      f('gitAccount', 'Conta Git', 'select', { options: ['Sem login Git', 'conta-exemplo'] }),
      f('branch', 'Branch', 'picker', { options: ['main'] }),
      f('commit', 'Commit', 'select', { options: ['a1b2c3d4'], when: ['versionMode', 'Commit'] }),
      f('tag', 'Tag', 'select', { options: ['v1.2.0'], when: ['versionMode', 'Tag'] }),
      f('autoStart', 'Iniciar a nova stack automaticamente', 'switch', { value: true }),
    ]),
    step('Volumes', [
      f('bulk', 'Aplicar a todos os volumes', 'choice', { options: ['Nova stack limpa', 'Partilhar volumes', 'Copiar dados'], value: 'Nova stack limpa' }),
      f('volumes', 'Volumes', 'list', { columns: ['Volume', 'Modo (Novo vazio / Partilhado / Cópia / Mapear)', 'Nome (Auto / Delete Declaration / Ajustar / Random)', 'Volume de destino (Mapear)'], value: [['loja_db', 'Cópia', 'Auto', '-']], hint: 'Na versão mais recente do Git este passo vem depois de Deploy e lista "Removidos na nova versão"' }),
      f('networks', 'Networks com nome fixo', 'list', { columns: ['Network', 'Nome (Auto / Delete Declaration / Ajustar / Random)'], value: [['proxy', 'Auto']] }),
      interruption('interruption'),
    ]),
    step('Variáveis', [
      info('only', 'Só quando o Compose tem de ser gerado; resumo de grupos, conflitos e variáveis simples'),
      f('groups', 'Grupos — mesmo valor', 'list', { columns: ['Ocorrências (container/variável)', 'Auto / Unificar / Separar', 'Chave .env'], value: [['api/DB_PASSWORD, db/POSTGRES_PASSWORD', 'Auto', 'DB_PASSWORD']] }),
      f('conflicts', 'Conflitos — mesmo nome, valores diferentes', 'list', { columns: ['Container', 'Valor', 'Nova chave'], value: [['api', '••••••••', 'API_PORT']] }),
      info('singles', 'Variáveis simples (sem conflitos), lista recolhida'),
    ]),
    step('Deploy', [
      f('gitPreview', 'Repositório clonado', 'preview', { value: 'branch main a1b2c3d4 · ficheiros Compose existentes e encontrados (clique usa)' }),
      f('images', 'Imagens no deploy', 'choice', { options: ['Descarregar imagens novamente', 'Usar imagens exatas da origem'], value: 'Descarregar imagens novamente' }),
      f('stage', 'Stage', 'select', { options: ['prod', 'test', 'dev'] }),
      f('version', 'Versão', 'text', { value: '1.0.0' }),
      ...envFields(),
      f('composePaths', 'Ficheiros Compose (um por linha)', 'textarea', { value: 'docker-compose.yml' }),
    ]),
    step('Portas', [f('ports', 'Portas publicadas', 'list', { columns: ['Porta', 'Auto / Editar / Descartar', 'Nova porta no host'], value: [['8080->80', 'Auto', '']] })]),
    step('Containers', [f('containers', 'Nomes de container', 'list', { columns: ['Container', 'Auto / Editar / Descartar', 'Novo nome'], value: [['loja-api', 'Auto', '']] })]),
    step('Resumo', [f('summary', 'Confirmar duplicação', 'preview', { value: 'Resumo por secção com "Editar"; nomes das variáveis sem valores' })]),
  ]),

  'stack-resume-duplicate': form('Retomar duplicação', 'ResumeDuplicateDialog.tsx', 'stacks', 'dialog', 'Retomar', [step('Análise', [
    f('plan', 'Falha, etapas e integridade dos volumes', 'preview', { value: 'Causa + conselho; etapas feita/falhada/pendente; integridade (inclui "não verificado", "em falta no destino")' }),
    f('stage', 'Etapa a retomar', 'choice', { options: ['Etapa recomendada', 'Outra etapa'], value: 'Etapa recomendada', hint: '"Escolher outra etapa"; obrigatória se a causa é desconhecida' }),
    interruption('interruption'),
  ])]),

  'stack-convert': form('Converter para stack KaxaFirme', 'ConvertStackDialog.tsx', 'stack-details', 'page', 'Converter e iniciar', [step('Conversão', [
    info('optional', 'Converter é opcional: só se quiser editar o Compose e as variáveis no KaxaFirme.'),
    f('plan', 'Origem reconhecida, containers a recriar, volumes preservados, portas e avisos', 'preview', { value: 'Reconstruído a partir dos containers em execução · 2 containers · 1 volume' }),
    f('ackReconstruction', 'Aceito que o Compose seja reconstruído a partir dos containers.', 'switch', { value: false, hint: 'só quando exigido' }),
    f('ackDrift', 'Aceito que a definição recuperada prevaleça sobre as diferenças acima.', 'switch', { value: false, hint: 'só quando exigido' }),
    f('ackDowntime', 'Aceito a interrupção da stack (containers removidos e recriados).', 'switch', { req: true, value: false }),
    typed('loja-api'),
  ])], { danger: true }),

  'stack-import': form('Importar stack', 'ImportStackDialog.tsx', 'stacks', 'page', 'Importar', [step('Stacks por importar', [
    f('project', 'Importar projeto', 'info', { value: 'Botão: abre Nova Stack com origem Projeto comprimido' }),
    f('search', 'Pesquisar stack ou servidor', 'text'),
    f('serverFilter', 'Servidor', 'select', { options: ['Todos os servidores', 'srv-exemplo'], value: 'Todos os servidores' }),
    f('environment', 'Ambiente', 'picker', { options: ['Produção', 'Testes'] }),
    f('refresh', 'Atualizar descoberta', 'info', { value: 'Botão (permissão de gerir servidores)' }),
    f('found', 'Stacks disponíveis', 'picker', { options: ['blog · srv-exemplo · Origem: Portainer · Git', 'crm · srv-exemplo · Origem: Não identificada'], hint: 'Botão "Importar" por linha, sem confirmação' }),
  ]), step('Snapshots', [info('snap', 'Painel de snapshots: ver snapshot-import, snapshot-delete; "Restaurar" abre a duplicação; exportar')])]),

  'snapshot-create': form('Criar snapshot da stack', 'CreateSnapshotDialog.tsx', 'stack-details', 'dialog', 'Criar snapshot', [step('Snapshot', [
    f('name', 'Nome do snapshot', 'text', { req: true, value: 'loja-api · 2027-01-01 10:00 UTC' }),
    f('description', 'Descrição (opcional)', 'textarea'),
    interruption('interruption'),
    f('includeImages', 'Incluir as imagens atuais', 'switch', { value: false }),
  ])]),

  'snapshot-import': form('Importar snapshot', 'ImportSnapshotDialog.tsx', 'stacks', 'dialog', 'Importar', [step('Ficheiro', [
    f('file', 'Ficheiro do snapshot', 'file', { req: true, hint: '.snapshot.tar' }),
    f('server', 'Servidor onde guardar os arquivos', 'select', { req: true, options: ['srv-exemplo'] }),
    f('name', 'Nome (opcional)', 'text', { hint: 'máx. 120' }),
  ])]),

  'snapshot-delete': confirm('Eliminar snapshot', 'SnapshotsPanel.tsx', 'stacks', 'Eliminar snapshot', 'Arquivos dos volumes e configuração guardada são apagados do servidor; deixa de ser possível repetir a cópia.', [ctx(), typed('nome-do-snapshot')], { danger: true }),

  'stacks-bulk-move-env': form('Migrar stacks de ambiente', 'BulkMoveStacksDialog.tsx', 'stacks', 'dialog', 'Migrar (n)', [step('Destino', [
    f('environment', 'Ambiente', 'select', { req: true, options: ['Testes', 'Produção'] }),
    f('lists', 'Vão migrar (n) / Ficam de fora (n) com motivo', 'preview', { value: 'Vão migrar (2): loja-api, site · Ficam de fora (1): crm' }),
  ])]),

  'stack-move-env': form('Migrar stack de ambiente', 'MoveStackEnvironmentDialog.tsx', 'stack-details', 'dialog', 'Migrar stack', [step('Destino', [
    f('environment', 'Ambiente', 'select', { req: true, options: ['Testes'], hint: 'só ambientes ligados ao servidor' }),
  ])]),

  'stack-relate': form('Relacionar stack', 'RelatedStacksBar.tsx', 'stack-details', 'dialog', 'Relacionar stack', [step('Relações', [
    f('related', 'Stacks relacionadas', 'list', { columns: ['Stack', 'Remover (X)'], value: [['loja-api-test', 'X']] }),
    f('add', 'Procurar stack a relacionar', 'picker', { options: ['loja-api-dev'] }),
  ])], { intro: 'A relação fica guardada só neste navegador.' }),

  'portainer-finish': form('Concluir migração do Portainer', 'FinishPortainerMigrationDialog.tsx', 'stack-details', 'dialog', 'Concluir migração', [step('Plano', [
    f('plan', 'Plano da migração', 'preview', { value: 'O que muda ao concluir' }),
    f('ack', 'Compreendo que os containers continuam como estão e que o próximo deploy os recria a partir do checkout do KaxaFirme.', 'switch', { req: true, value: false }),
  ])]),

  'portainer-adopt': form('Adotar stacks do Portainer', 'PortainerAdoptionDialog.tsx (usado nas definições Portainer)', 'settings', 'dialog', 'Adotar selecionadas (n)', [step('Stacks', [
    f('stacks', 'Stacks', 'multi', { options: ['blog', 'crm'], hint: 'Marcas: Já adotada / Bloqueada / Plano a zero / Parada: recria ao iniciar / Recriaria containers' }),
  ])]),

  'stack-cicd-enable': form('Ativar CI/CD', 'StackCicd.tsx', 'stack-details', 'dialog', 'Ativar CI/CD', [step('CI/CD', [
    info('kind', 'Git: cada commit na branch faz Atualizar; imagens: cada nova versão no registry faz pull e redeploy. Pode não ser elegível (motivo mostrado).'),
    f('poll', 'Verificação automática', 'select', { options: ['Desligada', '1 minuto', '5 minutos', '15 minutos', '1 hora'], value: '5 minutos' }),
  ])]),

  'stack-cicd-settings': form('Definições de CI/CD', 'StackCicd.tsx', 'stack-details', 'page', 'Deploy agora', [step('Pipeline', [
    f('enabled', 'Deploy automático', 'switch', { value: true, hint: 'Grava de imediato' }),
    f('poll', 'Verificação automática', 'select', { options: ['Desligada', '1 minuto', '5 minutos', '15 minutos', '1 hora'], value: '5 minutos', hint: 'Grava de imediato' }),
    f('hookUrl', 'URL do webhook', 'preview', { value: 'https://kx.example.com/hooks/exemplo' }),
    f('secret', 'Segredo', 'preview', { value: '••••••••', hint: 'mostrar/ocultar, copiar, "Gerar novo segredo"' }),
    info('state', 'Repositório, branch, último commit / imagens seguidas, última verificação; botões "Verificar agora", "Deploy agora", "Desativar CI/CD"'),
    f('runs', 'Execuções', 'list', { columns: ['Estado', 'Gatilho', 'Commit', 'Data'], value: [['Concluído', 'Webhook', 'a1b2c3d4', '2027-01-01']], hint: 'Clique abre registo' }),
  ])]),

  'stack-cicd-disable': confirm('Desativar o CI/CD desta stack?', 'StackCicd.tsx', 'stack-details', 'Desativar', 'O agente deixa de seguir o repositório e o histórico de execuções é apagado. A stack continua a correr.', [ctx()], { danger: true }),
  'stack-cicd-rotate': confirm('Gerar um novo segredo?', 'StackCicd.tsx', 'stack-details', 'Gerar', 'Webhooks com o segredo atual deixam de ser aceites.', [ctx()]),

  'stack-backup-plan-remove': confirm('Remover plano de backup?', 'StackBackupPlans.tsx', 'stack-details', 'Remover plano', 'Targets removidos ou desativados; os backups existentes ficam preservados. "Criar plano"/"Editar plano" usam o assistente da área de backups.', [ctx(), typed('nome-do-plano')], { danger: true }),

  'stack-infra-migrate': form('Serviços de infraestrutura', 'shared-services/StackInfraPanel.tsx', 'stack-details', 'page', 'Migrar para partilhado', [step('Serviços', [
    ...infraFields(),
    info('rules', 'Um só sentido de cada vez; trocar de partilhado exige passar por isolado; "Repor"; "Gerir serviços partilhados"'),
    f('progress', 'Progresso da migração', 'preview', { value: 'A começar a migração...' }),
  ])], { intro: 'Botão muda para "Migrar para isolado".' }),

  'stack-infra-migrate-confirm': confirm('Migrar para os serviços partilhados? / Voltar a isolar os serviços?', 'shared-services/StackInfraPanel.tsx', 'stack-details', 'Parar e migrar', 'A stack para enquanto os dados são copiados. Ao voltar a isolar, o conteúdo do volume antigo é substituído.', [ctx(), typed('loja-api')], { danger: true }),

  'shared-service-new': form('Novo serviço partilhado', 'shared-services/SharedServiceDialog.tsx', 'stack-details', 'dialog', 'Criar serviço', [step('Serviço', [
    f('server', 'Servidor', 'select', { req: true, options: ['srv-exemplo'], hint: 'fixo quando vem de uma stack' }),
    f('kind', 'Tipo', 'select', { req: true, options: ['PostgreSQL', 'Redis', 'MinIO'] }),
    f('name', 'Nome', 'text', { req: true, value: 'postgres-dev', hint: 'máx. 60' }),
    f('image', 'Imagem', 'text', { value: '', hint: 'Vazio usa a recomendada; só na criação' }),
    f('memory', 'Memória máxima (MB)', 'number', { value: 1024 }),
    f('cpus', 'CPU máximo', 'number', { value: 2 }),
  ])], { edit: true, intro: 'Em edição só mudam nome e limites; o contentor é recriado.' }),

  'containers-action': confirm('Stop / Recriar / Kill / Remove containers selecionados?', 'pages/StackDetails.tsx', 'stack-details', 'Stop / Recriar / Kill / Remove', 'Stop não pede texto; as restantes pedem o nome (um) ou CONFIRMAR (vários). Start, Restart, Resume, Pause não confirmam.', [ctx(), info('list', '2 containers serão afetados: api, worker.'), typed('CONFIRMAR')], { danger: true }),

  'resources-remove': confirm('Remover recursos selecionados?', 'pages/StackDetails.tsx', 'stack-details', 'Remover', 'Containers e volumes selecionados; com volumes há dupla confirmação com contagem.', [ctx(), typed('CONFIRMAR')], { danger: true }),

  'containers-pull-recreate': confirm('Pull e recriar containers?', 'pages/StackDetails.tsx', 'stack-details', 'Pull e recriar', 'As imagens são descarregadas e, se houver versão diferente, os containers são recriados.', [ctx(), typed('nome do container ou CONFIRMAR')]),

  'image-pull-recreate': confirm('Pull e recriar (separador Imagens)', 'StackInspect.tsx', 'stack-details', 'Pull e recriar', 'Descarrega a imagem e recria o container, com pequena interrupção. Volumes mantidos.', [ctx(), typed('loja-api-1')]),

  'port-publish': form('Publicar porta', 'ContainerPortBinding.tsx', 'stack-details', 'page', 'Publicar porta', [step('Porta', [
    f('active', 'Publicações ativas', 'list', { columns: ['Porta', 'Modo', 'Validade', 'Remover'], value: [['8080 -> 80/tcp', 'túnel SSH', '1 h', 'Remover']] }),
    info('inside', 'No container: 80/tcp'),
    f('hostPort', 'No servidor do KaxaFirme / No servidor da stack', 'number', { req: true, value: 8080, hint: '1-65535, disponibilidade verificada ao escrever' }),
    f('method', 'Como', 'choice', { options: ['Encaminhamento', 'Direto'], value: 'Encaminhamento' }),
    f('mode', 'Onde', 'choice', { options: ['Túnel SSH', 'Servidor da stack'], value: 'Túnel SSH' }),
    f('duration', 'Duração', 'choice', { options: ['Temporária', 'Stand-by', 'Permanente'], value: 'Temporária' }),
    f('minutes', 'Tempo disponível em minutos', 'number', { value: 60, when: ['duration', 'Temporária'], hint: '1 min a 7 dias; atalhos 1 h, 6 h, 24 h, 7 dias' }),
    f('idle', 'Minutos sem conexões', 'number', { value: 15, when: ['duration', 'Stand-by'], hint: '1 min a 24 h; atalhos 5, 15, 30 min, 1 h' }),
  ])]),

  'domain-publish': form('Publicar domínios', 'ContainerDomains.tsx', 'stack-details', 'steps', 'Publicar', [
    step('Domínios', [
      f('source', 'Origem da publicação', 'choice', { options: ['Manual', 'publish.template', 'Automática'], value: 'Manual', hint: 'só ao criar' }),
      f('container', 'Container', 'select', { options: ['loja-api-1'] }),
      f('name', 'Nome da configuração', 'text', { req: true, value: 'app.example.com', hint: 'não muda em edição' }),
      f('domains', 'Domínios', 'textarea', { req: true, value: 'app.example.com\nwww.example.com' }),
      f('check', 'Verificar domínios', 'preview', { value: 'Disponibilidade e usos atuais' }),
      f('replaceUse', 'Substituir o que já usa estes domínios', 'switch', { value: false, adv: true }),
      f('alias', 'Alias na wnet', 'select', { options: ['loja-api'] }),
      f('port', 'Porta do upstream', 'select', { options: ['80/TCP', '3000/TCP'] }),
    ]),
    step('Segurança', [
      f('ssl', 'Certificado', 'choice', { options: ['Sem SSL', 'Let’s Encrypt', 'Autoassinado', 'Bindnet SSL'], value: 'Sem SSL', hint: 'opções dependem do servidor' }),
      f('forceHttps', 'Obrigar HTTPS e redirecionar HTTP', 'switch', { value: false, when: ['ssl', ['Let’s Encrypt', 'Autoassinado', 'Bindnet SSL']] }),
      f('zoneMode', 'Zonas de acesso', 'choice', { options: ['Zonas por omissão do servidor', 'Todos os países', 'Escolher países'], value: 'Zonas por omissão do servidor', hint: 'em edição a 1.ª opção é "Manter as zonas atuais"; não existe em Bindnet' }),
      f('countries', 'Países', 'tags', { when: ['zoneMode', 'Escolher países'], value: ['PT'], hint: 'botões de regiões + pesquisa "Procurar país"' }),
      f('maxBody', 'Upload máximo (MB)', 'number', { value: 100, adv: true }),
      f('connect', 'Conexão (segundos)', 'number', { value: 10, adv: true }),
      f('read', 'Leitura (segundos)', 'number', { value: 3600, adv: true }),
      f('send', 'Envio (segundos)', 'number', { value: 3600, adv: true }),
      f('websocket', 'WebSocket', 'switch', { value: true, adv: true }),
      f('directives', 'Diretivas adicionais para location /', 'list', { columns: ['Diretiva'], value: [['proxy_buffering off;']], adv: true }),
    ]),
    step('Revisão', [f('preview', 'Confirmar publicação', 'preview', { value: 'Resumo e configuração nginx gerada' })]),
  ], { edit: true, intro: 'Edição: "Editar publicação" / "Guardar alterações". Resultado segue no painel Operações.' }),

  'domain-publish-template': form('Publicar a partir do publish.template', 'domains/StackTemplatePublisher.tsx', 'stack-details', 'page', 'Publicar', [step('Publicações', [
    f('stack', 'Stack', 'picker', { options: ['loja-api'], hint: 'omitido quando a stack já é conhecida' }),
    f('publications', 'Publicações declaradas', 'list', { columns: ['Publicar', 'Nome', 'Domínios públicos', 'Configuração nginx'], value: [['sim', 'api', 'api.example.com', 'ver']] }),
    f('domains', 'Domínios públicos', 'text', { value: 'app.example.com www.app.example.com' }),
  ])]),

  'domain-publish-auto': form('Publicação automática da stack', 'domains/StackAutoPublish.tsx', 'stack-details', 'dialog', 'Publicar', [step('Domínio base', [
    f('base', 'Domínio base da stack', 'text', { req: true, value: 'loja.example.com', hint: 'Sugestão das zonas locais; botão "Ver serviços"' }),
    f('wildcard', 'Um só certificado curinga para a stack', 'switch', { value: false }),
    f('items', 'Serviços a publicar', 'preview', { value: 'api.loja.example.com (publish.template ou etiqueta kxf.publish.port)' }),
  ])]),

  'domain-remove': confirm('Remover publicação?', 'StackDomains.tsx', 'stack-details', 'Remover publicação', 'O site é desativado e o ficheiro apagado do nginx gerido; os domínios deixam de ser servidos. O certificado fica.', [ctx('Stack, Container, Domínios, Destino, Certificado'), typed('app.example.com')], { danger: true }),
  'domain-replace': confirm('Substituir o que já usa estes domínios?', 'StackDomains.tsx', 'stack-details', 'Substituir e retomar', 'Ao retomar: o site atual é desativado (ficheiro guardado) e esta publicação passa a responder.', [ctx('Domínios, Site a desativar, Também deixam de responder')]),

  'network-connect': form('Ligar a uma rede / Editar aliases', 'StackNetworks.tsx, ContainerNetworksDialog.tsx', 'stack-details', 'dialog', 'Ligar', [step('Rede', [
    f('container', 'Container', 'select', { options: ['loja-api-1'], hint: 'só ao ligar' }),
    f('network', 'Rede', 'select', { req: true, options: ['wnet', 'proxy'], hint: 'só ao ligar' }),
    f('aliases', 'Aliases', 'tags', { value: ['api'], hint: 'Opcional; Enter para adicionar' }),
  ])], { edit: true, intro: 'Aplica-se ao container em execução; ao recriar volta ao Compose. Botão em edição: "Guardar aliases".' }),
  'network-disconnect': confirm('Desligar container da rede?', 'StackNetworks.tsx, ContainerBadges.tsx, ContainerNetworksDialog.tsx', 'stack-details', 'Desligar', 'O container deixa de comunicar por esta rede e pelos seus aliases.', [ctx(), typed('nome-da-rede')], { danger: true }),

  'image-create': form('Criar imagem', 'CreateImageDialog.tsx', 'stack-details', 'dialog', 'Criar imagem', [step('Imagem', [
    f('registry', 'Registry', 'select', { req: true, options: ['conta-exemplo · utilizador'] }),
    f('repository', 'Repositório', 'text', { req: true, value: 'meu-servico' }),
    f('tag', 'Tag', 'text', { req: true, value: 'latest' }),
    f('preview', 'Referência', 'preview', { value: 'utilizador/meu-servico:latest' }),
    f('volumes', 'Incorporar dados de volumes', 'multi', { options: ['loja_uploads'], hint: 'quem usar a imagem tem acesso aos dados' }),
    f('publish', 'Publicar no registry depois de criar', 'switch', { value: false }),
    f('removeAfter', 'Remover a imagem do servidor depois de publicada', 'switch', { value: false, when: ['publish', true] }),
  ])], { intro: 'Botão passa a "Criar e publicar".' }),

  'database-download': form('Descarregar dados', 'DatabaseDownloadDialog.tsx', 'stack-details', 'page', 'Descarregar', [step('Exportação', [
    f('tab', 'Tipo', 'choice', { options: ['Backup (dump)', 'Dados CSV / JSON'], value: 'Backup (dump)' }),
    f('scope', 'O que descarregar', 'select', { options: ['Todas as bases de dados', 'Uma base de dados', 'Várias bases de dados', 'Objetos específicos'], value: 'Todas as bases de dados', when: ['tab', 'Backup (dump)'] }),
    f('databases', 'Bases de dados a exportar (com filtro)', 'multi', { options: ['app', 'analytics'], when: ['scope', 'Várias bases de dados'] }),
    f('dumpDatabase', 'Base de dados', 'select', { options: ['app'], when: ['scope', ['Uma base de dados', 'Objetos específicos']] }),
    f('objects', 'Esquemas, tabelas/coleções, utilizadores', 'multi', { options: ['public.users', 'public.orders'], when: ['scope', 'Objetos específicos'] }),
    f('dumpOptions', 'Opções do dump (só esquema, só dados, limpar antes, flags)', 'multi', { options: ['Só esquema', 'Só dados', 'Limpar antes de restaurar'], adv: true }),
    f('users', 'Incluir utilizadores e permissões', 'switch', { value: false, when: ['tab', 'Backup (dump)'] }),
    f('compress', 'Comprimir (gzip)', 'switch', { value: true, when: ['tab', 'Backup (dump)'] }),
    f('custom', 'Formato personalizado do pg_dump (-Fc, para pg_restore)', 'switch', { value: false, adv: true, when: ['scope', ['Uma base de dados', 'Várias bases de dados']] }),
    f('dataDatabase', 'Base de dados (CSV/JSON)', 'select', { req: true, options: ['app'], when: ['tab', 'Dados CSV / JSON'] }),
    f('table', 'Tabela / Coleção (com filtro)', 'picker', { options: ['public.users · 12 MB'], when: ['tab', 'Dados CSV / JSON'] }),
    f('format', 'Formato', 'select', { options: ['CSV', 'JSON'], value: 'CSV', when: ['tab', 'Dados CSV / JSON'] }),
    f('limit', 'Limite de linhas (opcional)', 'number', { when: ['tab', 'Dados CSV / JSON'] }),
  ])]),

  'container-restore': form('Restaurar container', 'ContainerRestoreDialog.tsx', 'stack-details', 'page', 'Confirmar Restauro', [step('Origem', [
    f('mode', 'Modo de restauro', 'choice', { options: ['Restauro padrão', 'Ao vivo', 'Ficheiro descarregado', 'Comando customizado'], value: 'Restauro padrão', hint: 'Ao vivo e Ficheiro só em bases de dados classificadas' }),
    f('backup', 'Backup (próprios / todos, só compatíveis)', 'picker', { options: ['loja-db-2027-01-01.sql.gz'], when: ['mode', ['Restauro padrão', 'Comando customizado']] }),
    f('liveSource', 'Container de origem (ao vivo)', 'picker', { options: ['loja-db-prod · srv-exemplo'], when: ['mode', 'Ao vivo'] }),
    f('liveWhat', 'O que copiar (bases, objetos e opções) e pré-visualização dos comandos', 'preview', { value: 'pg_dump ... | psql ...', when: ['mode', 'Ao vivo'] }),
    f('file', 'Ficheiro descarregado (dump, pacote, CSV ou JSON)', 'file', { when: ['mode', 'Ficheiro descarregado'] }),
    f('fileTarget', 'Formato, base, esquema e tabela de destino', 'text', { when: ['mode', 'Ficheiro descarregado'], value: 'app.public.users' }),
    f('command', 'Comando de restauro', 'code', { value: 'psql -U "$POSTGRES_USER"', when: ['mode', 'Comando customizado'], hint: 'corre com sh -lc; backup chega por stdin' }),
    info('summary', 'Atenção: resumo do que vai acontecer. Depois: Progresso do Restauro, "Tentar Novamente".'),
  ])], { danger: true }),

  'container-restore-confirm': form('Restaurar container? (dupla confirmação)', 'ContainerRestoreDialog.tsx', 'stack-details', 'confirm', 'Restaurar', [
    step('Confirmação', [ctx(), typed('nome-do-container')]),
    step('Última confirmação', [info('text', 'Os dados atuais do destino serão substituídos e não podem ser recuperados.'), f('typed2', 'Escreva CONFIRMAR', 'text', { req: true })]),
  ], { danger: true }),

  'volume-restore': form('Restaurar volume', 'VolumeRestoreDialog.tsx', 'stack-details', 'page', 'Confirmar Restauro', [step('Origem', [
    f('source', 'Origem do restauro', 'choice', { options: ['Próprios', 'Outros backups', 'Volumes', 'Link', 'Ficheiro'], value: 'Próprios' }),
    f('backup', 'Backup (Procurar por ficheiro ou target...)', 'picker', { options: ['loja_db-2027-01-01.tar.gz'], when: ['source', ['Próprios', 'Outros backups']] }),
    f('volume', 'Volume de origem (Procurar volume ou servidor...)', 'picker', { options: ['loja_db_old · srv-exemplo'], when: ['source', 'Volumes'] }),
    f('url', 'Link do backup', 'url', { value: 'https://exemplo.example.com/backup.tar.gz', when: ['source', 'Link'] }),
    f('file', 'Ficheiro de backup', 'file', { when: ['source', 'Ficheiro'], hint: '.tar .tar.gz .tgz' }),
    f('preventive', 'Criar backup preventivo do volume antes do restauro', 'switch', { value: true, when: ['source', 'Outros backups'] }),
    info('progress', 'Depois: Progresso do Restauro, "Tentar Novamente"'),
  ])], { danger: true }),

  'volume-restore-confirm': form('Restaurar volume (dupla confirmação)', 'VolumeRestoreDialog.tsx', 'stack-details', 'confirm', 'Restaurar', [
    step('Confirmação', [typed('nome-do-volume')]),
    step('Última confirmação', [f('typed2', 'Escreva CONFIRMAR', 'text', { req: true })]),
  ], { danger: true }),

  'volume-clear': form('Limpar os dados do volume?', 'hooks/use-clear-volume.tsx (badge de volumes)', 'stack-details', 'confirm', 'Limpar dados', [
    step('Confirmação 1', [ctx(), typed('nome-do-volume'), info('wait', 'Contagem de 10 s')]),
    step('Confirmação 2', [f('typed2', 'Escreva CONFIRMAR', 'text', { req: true }), info('wait2', 'Contagem de 10 s')]),
    step('Volume em uso (só se houver containers a correr)', [f('typed3', 'Escreva CONFIRMAR', 'text', { req: true }), info('w', '"Limpar mesmo assim" pode corromper os dados')]),
  ], { danger: true }),

  'classify': form('Classificar volume / container / imagem', 'resources/ClassifyDialog.tsx', 'stack-details', 'dialog', 'Escolher tipo', [step('Tipo', [
    info('current', 'Tipo atual: reconhecido automaticamente ou definido por si'),
    f('search', 'Procurar tipo', 'text'),
    f('kind', 'Tipos', 'picker', { options: ['PostgreSQL', 'Redis', 'ERP interno'], hint: 'Clique grava; "Sem classificação", "Repor automático", "Novo tipo"' }),
  ])]),
  'classify-kind': form('Novo tipo / Editar tipo', 'resources/ClassifyDialog.tsx', 'stack-details', 'dialog', 'Criar e aplicar', [step('Tipo', [
    f('name', 'Nome', 'text', { req: true, value: 'ERP interno', hint: 'máx. 40' }),
    f('logo', 'Logótipo', 'file', { req: true, hint: 'PNG, JPEG, WebP, GIF ou SVG; reduzido a 128 px' }),
  ])], { edit: true }),
  'classify-kind-delete': confirm('Eliminar o tipo?', 'resources/ClassifyDialog.tsx', 'stack-details', 'Eliminar tipo', 'Removido de todos os volumes e imagens em todos os servidores.', [typed('nome-do-tipo')], { danger: true }),
  'env-resolver': form('Resolver .env de um stage (kxf env resolve)', 'env-resolver/EnvResolver.tsx', 'env-resolver', 'page', 'Rever alterações', [step('Variáveis', [
    info('project', 'Projeto e pasta local; idioma PT/EN'),
    f('stage', 'Stage a resolver', 'choice', { options: ['.env.dev', '.env.prod'], value: '.env.dev', hint: 'Marca se o ficheiro existe; com alterações por gravar: "Descartar e mudar" / "Continuar a editar"' }),
    f('paste', 'Colar bloco de variáveis', 'code', { hint: 'Igual a env-paste' }),
    f('search', 'Procurar variável', 'text'),
    ...templateFields(),
    f('extras', 'Variáveis fora do template', 'env', { value: [['EXTRA', '1']], hint: 'mantidas até remover' }),
    info('status', 'N por configurar / Todas as variáveis estão configuradas. Botões "Cancelar" e "Rever alterações".'),
  ])]),
  'env-resolver-save': form('Rever e gravar .env', 'env-resolver/EnvResolver.tsx', 'env-resolver', 'dialog', 'Gravar .env.dev', [step('Revisão', [
    info('gitignore', 'Aviso quando o Git não ignora o ficheiro'),
    info('networks', 'Aviso: redes em falta são criadas ao gravar'),
    f('diff', 'Alterações nas variáveis', 'preview', { value: '+ NOVA  ~ ALTERADA  - REMOVIDA' }),
    info('after', 'Depois: "Ficheiro gravado", "Continuar a editar", "Fechar"; botão "Voltar"'),
  ])]),
});
})();
