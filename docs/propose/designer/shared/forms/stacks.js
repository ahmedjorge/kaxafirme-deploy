// Proposta dos formulários da área "stacks". Valores de exemplo inventados.
(() => {
const f = (id, label, type, extra = {}) => ({ id, label, type, ...extra });
const sec = (title, fields) => ({ title, fields });
const form = (title, src, page, group, layout, submit, steps, extra = {}) => ({ title, src, page, group, layout, submit, danger: false, steps, ...extra });
const confirm = (title, src, page, group, submit, intro, extra = {}, fields = []) => form(title, src, page, group, 'confirm', submit, [{ fields }], { intro, ...extra });
const gone = (old, ids, why) => Object.fromEntries(ids.map(id => [`${old}.${id}`, why]));

// Variáveis: a mesma tabela em todos os formulários.
const envFrom = ['env', 'envText', 'envCommand', 'templateChoice', 'templateImmutable', 'templateComputed', 'templateOutside'];
const env = (extra = {}) => f('env', 'Variáveis', 'env', { from: envFrom, value: [['APP_ENV', 'production'], ['DB_PASSWORD', '••••••']], ...extra });
const envGone = old => ({
  ...gone(old, ['envMode'], 'passa a botão «Tabela / Texto» na tabela'),
  ...gone(old, ['envSearch'], 'caixa de pesquisa no topo da tabela'),
});
const templateGone = old => ({
  ...gone(old, ['templatePlacement'], 'as variáveis por preencher aparecem sempre no topo'),
  ...gone(old, ['templateFree'], 'o modo «Texto» já deixa editar tudo'),
  ...gone(old, ['templateGuide'], 'passa a ligação ao lado do ficheiro de exemplo'),
});
const interruption = (extra = {}) => f('interruption', 'Enquanto os dados são copiados', 'choice', { options: ['Parar só esta stack', 'Parar tudo o que usa os volumes', 'Não parar nada'], value: 'Parar só esta stack', ...extra });
const typedName = (name, extra = {}) => f('typed', `Escreva ${name} para confirmar`, 'text', { req: true, match: name, ...extra });
const git = ['origin', 'Repositório Git'], notGit = ['origin', ['Compose', 'Projeto comprimido']];

Object.assign(window.FORMS ||= {}, {
  'stack-new': form('Nova stack', 'StackDialog.tsx', 'stacks', 'Stacks', 'steps', 'Criar e arrancar', [
    sec('De onde vem', [
      f('name', 'Nome', 'text', { req: true, placeholder: 'loja-api' }),
      f('server', 'Servidor', 'select', { req: true, options: ['srv-exemplo (192.0.2.10)', 'srv-dois (192.0.2.11)'] }),
      f('origin', 'Origem', 'choice', { options: ['Repositório Git', 'Compose', 'Projeto comprimido'], value: 'Repositório Git' }),
      f('gitAccount', 'Conta Git', 'select', { options: ['Sem conta', 'conta-exemplo'], value: 'Sem conta', when: git }),
      f('repoUrl', 'Repositório', 'picker', { req: true, from: ['repoMode', 'repository'], options: ['org/loja-api', 'org/site'], placeholder: 'Escolha da conta ou cole o URL', when: git }),
      f('branch', 'Branch ou tag', 'picker', { options: ['main', 'v1.2.0'], value: 'main', when: git }),
      f('composeFile', 'Carregar ficheiro Compose', 'file', { hint: '.yml ou .yaml', when: ['origin', 'Compose'] }),
      f('composeContent', 'Compose', 'code', { placeholder: 'services:\n  app:\n    image: nginx:alpine', when: ['origin', 'Compose'] }),
      f('archive', 'Projeto', 'file', { hint: 'ZIP, TAR, RAR ou 7z, até 256 MB.', when: ['origin', 'Projeto comprimido'] }),
      f('archiveCompose', 'Ficheiro Compose do projeto', 'select', { options: ['docker-compose.yml'], value: 'docker-compose.yml', when: ['origin', 'Projeto comprimido'] }),
      f('composePaths', 'Ficheiros Compose, por ordem', 'list', { columns: ['Caminho'], value: [['docker-compose.yml']], adv: true, when: git }),
      f('environment', 'Ambiente', 'picker', { options: ['Produção', 'Testes'], value: 'Produção', adv: true }),
      f('dockerHub', 'Conta Docker Hub', 'select', { options: ['Sem conta', 'conta-exemplo'], value: 'Sem conta', adv: true }),
    ]),
    sec('Variáveis', [
      f('stage', 'Stage', 'select', { req: true, options: ['prod', 'test', 'dev'], value: 'prod', when: notGit }),
      f('version', 'Versão', 'text', { req: true, value: '1.0.0', when: notGit }),
      env(),
      f('envPaste', 'Colar bloco de variáveis', 'code', { from: ['envDiff'], placeholder: 'APP_ENV=production', adv: true }),
      f('templateFile', 'Ficheiro de exemplo (.env.template)', 'file', { hint: 'Até 1 MB.', adv: true }),
      f('infra', 'Serviços partilhados', 'list', { columns: ['Serviço', 'Onde corre'], value: [['db (PostgreSQL 16)', 'Só nesta stack']], adv: true }),
    ]),
    sec('Rever e arrancar', [
      f('summary', 'O que vai ser criado', 'preview', { value: 'loja-api em srv-exemplo (Produção)\nRepositório org/loja-api, branch main\n12 variáveis, 3 secretas\nArranca logo a seguir.' }),
    ]),
  ], { was: ['stack-new'], gone: {
    ...gone('stack-new', ['readRepo'], 'o repositório é lido sozinho ao escolher a branch'),
    ...gone('stack-new', ['infraHint'], 'os serviços só aparecem quando existem'),
    ...envGone('stack-new'), ...templateGone('stack-new'),
  } }),

  'stack-edit': form('Editar stack', 'StackDialog.tsx', 'stack-details', 'Stacks', 'page', 'Guardar alterações', [
    sec('Origem', [
      f('gitAccount', 'Conta Git', 'select', { options: ['Sem conta', 'conta-exemplo'], value: 'Sem conta' }),
      f('repoUrl', 'Repositório', 'picker', { from: ['repoMode', 'repository'], options: ['org/loja-api', 'org/site'] }),
      f('branch', 'Branch ou tag', 'picker', { options: ['main', 'v1.2.0'], value: 'main' }),
      f('composePaths', 'Ficheiros Compose, por ordem', 'list', { columns: ['Caminho'], value: [['docker-compose.yml']] }),
      f('dockerHub', 'Conta Docker Hub', 'select', { options: ['Sem conta', 'conta-exemplo'], value: 'Sem conta', adv: true }),
    ]),
    sec('Variáveis', [env()]),
    sec('Aplicar', [
      f('review', 'O que muda', 'preview', { value: '+ LOG_LEVEL\n~ APP_URL\nNada mais muda.' }),
      f('apply', 'Depois de guardar', 'choice', { from: ['saveOnly'], options: ['Aplicar agora', 'Aplicar mais tarde'], value: 'Aplicar agora' }),
      f('pullGit', 'Atualizar o repositório', 'switch', { value: false, adv: true }),
      f('pullImages', 'Descarregar imagens novas', 'switch', { value: false, adv: true }),
    ]),
  ], { was: ['stack-edit-footer'], edit: true, gone: {
    ...gone('stack-edit-footer', ['pending'], 'passa a aviso na página da stack'),
    ...gone('stack-edit-footer', ['progress'], 'o progresso aparece no painel de operações'),
  } }),

  'stack-update': form('Atualizar stack', 'StackDialog.tsx', 'stack-details', 'Stacks', 'dialog', 'Atualizar e aplicar', [sec('Atualização', [
    f('review', 'O que vai mudar', 'preview', { value: 'Código: 3 commits novos em main\nImagens: api 1.4.0 → 1.5.0\nVariáveis: 1 nova por preencher' }),
    env({ label: 'Variáveis novas', value: [['LOG_LEVEL', 'info']] }),
    f('git', 'Atualizar o código', 'switch', { value: true, adv: true }),
    f('image', 'Descarregar imagens', 'switch', { value: true, adv: true }),
    f('redeploy', 'Aplicar aos containers', 'switch', { value: true, adv: true }),
    f('templateFile', 'Ficheiro de exemplo (.env.template)', 'file', { adv: true }),
  ])], { was: ['stack-update'], gone: {
    ...gone('stack-update', ['gitProgress'], 'o progresso aparece no painel de operações'),
    ...gone('stack-update', ['skip'], 'as variáveis só aparecem quando há novas'),
    ...envGone('stack-update'), ...templateGone('stack-update'),
  } }),

  'stack-env': form('Variáveis da stack', 'EnvDiffDialog.tsx', 'stack-details', 'Variáveis', 'page', 'Guardar e aplicar', [
    sec('Variáveis', [
      env(),
      f('templateFile', 'Ficheiro de exemplo (.env.template)', 'file', { adv: true }),
    ]),
    sec('Colar bloco', [
      f('text', 'Bloco de variáveis', 'code', { placeholder: 'APP_ENV=production' }),
      f('decide', 'Diferenças a aceitar', 'list', { from: ['pick'], columns: ['Variável', 'Mudança', 'Aceitar'], value: [['LOG_LEVEL', 'Nova', 'Sim'], ['APP_URL', 'Alterada', 'Sim']] }),
    ]),
    sec('Guardar', [
      f('review', 'O que muda', 'preview', { value: '+ LOG_LEVEL\n~ APP_URL' }),
      f('apply', 'Aplicar agora aos containers', 'switch', { value: true }),
    ]),
  ], { was: ['env-diff', 'env-paste'], edit: true, gone: gone('env-diff', ['reveal'], 'passa a botão para mostrar os valores') }),

  'stack-identity': form('Stage e versão', 'StackIdentityDialog.tsx', 'stack-details', 'Stacks', 'dialog', 'Guardar', [sec('Identificação', [
    f('stage', 'Stage', 'select', { options: ['prod', 'test', 'dev'], value: 'prod' }),
    f('version', 'Versão', 'text', { value: '1.0.0' }),
  ])], { intro: 'Os containers não são parados nem recriados.', edit: true }),

  'stack-switch-branch': form('Mudar de branch', 'SwitchStackBranchDialog.tsx', 'stack-details', 'Stacks', 'dialog', 'Mudar e aplicar', [sec('Branch', [
    f('branch', 'Nova branch', 'picker', { req: true, from: ['search'], options: ['develop', 'release'] }),
    env({ label: 'Variáveis', adv: true }),
    f('composePaths', 'Ficheiros Compose', 'textarea', { value: 'docker-compose.yml', adv: true }),
  ])], { intro: 'loja-api passa de main para a branch escolhida e é aplicada logo.', gone: {
    ...gone('stack-switch-branch', ['current', 'warn'], 'passa ao texto de abertura'), ...envGone('stack-switch-branch'),
  } }),

  'stack-apply-files': confirm('Aplicar os ficheiros da pasta?', 'pages/StackDetails.tsx', 'stack-details', 'Stacks', 'Aplicar ficheiros',
    'loja-api em srv-exemplo lê o Compose e as variáveis da pasta e recria só os containers que mudaram. Os volumes ficam como estão.',
    { gone: gone('stack-apply-files', ['context'], 'passa ao texto') }),

  'stack-unlink': confirm('Deixar de gerir loja-api?', 'pages/StackDetails.tsx', 'stack-details', 'Stacks', 'Deixar de gerir',
    'A stack sai do KaxaFirme. Os containers, redes e volumes em srv-exemplo continuam a funcionar e pode voltar a importá-la.',
    { was: ['stack-unlink', 'stack-unlink-bulk'], gone: {
      ...gone('stack-unlink', ['context'], 'passa ao texto'), ...gone('stack-unlink', ['typed'], 'não há perda de dados'),
      ...gone('stack-unlink-bulk', ['list'], 'passa ao texto'), ...gone('stack-unlink-bulk', ['typed'], 'não há perda de dados'),
    } }),

  'stack-stop': confirm('Parar loja-api?', 'pages/Stacks.tsx', 'stacks', 'Stacks', 'Parar stack',
    'Os serviços de loja-api em srv-exemplo ficam indisponíveis até voltar a iniciá-la. Os dados mantêm-se.',
    { was: ['stack-stop-bulk'], danger: true, gone: gone('stack-stop-bulk', ['list'], 'passa ao texto') }),

  'stack-down': form('Retirar loja-api do servidor?', 'StackDownDialog.tsx', 'stack-details', 'Stacks', 'confirm', 'Retirar do servidor', [{ fields: [
    f('mode', 'Dados', 'choice', { options: ['Manter os dados', 'Apagar os dados'], value: 'Manter os dados' }),
    f('unlink', 'Deixar também de gerir a stack', 'switch', { value: false }),
    typedName('loja-api', { when: ['mode', 'Apagar os dados'] }),
  ] }], { intro: 'Os containers e as redes de loja-api são removidos de srv-exemplo. Apagar os dados remove também os volumes que mais ninguém usa, sem recuperação.',
    danger: true, was: ['stack-down', 'stack-down-data-confirm'], gone: {
      ...gone('stack-down-data-confirm', ['context', 'text'], 'passa ao texto'),
      ...gone('stack-down-data-confirm', ['wait', 'typed2', 'wait2'], 'uma só confirmação, sem contagens'),
    } }),

  'stack-duplicate': form('Duplicar stack', 'DuplicateStackDialog.tsx', 'stacks', 'Stacks', 'steps', 'Duplicar stack', [
    sec('Destino', [
      f('name', 'Nome', 'text', { req: true, value: 'loja-api-copia' }),
      f('server', 'Servidor de destino', 'select', { req: true, options: ['srv-exemplo (192.0.2.10)', 'srv-dois (192.0.2.11)'] }),
      f('versionMode', 'Versão do código', 'choice', { options: ['A mesma', 'A mais recente', 'Commit', 'Tag'], value: 'A mesma' }),
      f('commit', 'Commit', 'select', { options: ['a1b2c3d4'], when: ['versionMode', 'Commit'] }),
      f('tag', 'Tag', 'select', { options: ['v1.2.0'], when: ['versionMode', 'Tag'] }),
      f('autoStart', 'Arrancar depois de duplicar', 'switch', { value: true }),
      f('environment', 'Ambiente', 'picker', { options: ['Produção', 'Testes'], value: 'Testes', adv: true }),
      f('gitAccount', 'Conta Git', 'select', { options: ['Sem conta', 'conta-exemplo'], adv: true }),
      f('repoUrl', 'Repositório', 'url', { placeholder: 'https://git.example.com/org/loja-api.git', adv: true }),
      f('branch', 'Branch', 'picker', { options: ['main'], value: 'main', adv: true }),
    ]),
    sec('Dados', [
      f('bulk', 'Volumes', 'choice', { options: ['Copiar os dados', 'Começar vazio', 'Usar os mesmos volumes'], value: 'Copiar os dados' }),
      interruption({ when: ['bulk', 'Copiar os dados'] }),
      f('volumes', 'Escolher volume a volume', 'list', { columns: ['Volume', 'Dados', 'Nome', 'Volume de destino'], value: [['loja_db', 'Copiar', 'Automático', '']], adv: true }),
      f('networks', 'Redes com nome fixo', 'list', { columns: ['Rede', 'Nome'], value: [['proxy', 'Manter']], adv: true }),
      f('captureFs', 'Copiar também as alterações feitas dentro dos containers', 'switch', { value: false, adv: true }),
    ]),
    sec('Configuração', [
      f('stage', 'Stage', 'select', { options: ['prod', 'test', 'dev'], value: 'test' }),
      f('version', 'Versão', 'text', { value: '1.0.0' }),
      env(),
      f('conflicts', 'Variáveis repetidas entre containers', 'list', { from: ['groups'], columns: ['Onde aparece', 'Juntar ou separar', 'Nome'], value: [['api, db', 'Juntar', 'DB_PASSWORD']] }),
      f('ports', 'Portas publicadas', 'list', { columns: ['Porta', 'O que fazer', 'Porta nova'], value: [['8080 → 80', 'Automática', '']] }),
      f('containers', 'Nomes dos containers', 'list', { columns: ['Container', 'O que fazer', 'Nome novo'], value: [['loja-api', 'Automático', '']], adv: true }),
      f('images', 'Imagens', 'choice', { options: ['Descarregar de novo', 'Usar exatamente as da origem'], value: 'Descarregar de novo', adv: true }),
      f('composePaths', 'Ficheiros Compose', 'textarea', { value: 'docker-compose.yml', adv: true }),
    ]),
    sec('Rever', [
      f('summary', 'O que vai ser criado', 'preview', { from: ['gitPreview'], value: 'loja-api-copia em srv-exemplo (Testes)\nmain a1b2c3d4 · docker-compose.yml\nVolume loja_db copiado (1,2 GB): loja-api para durante a cópia\nPorta 8081 → 80' }),
    ]),
  ], { gone: {
    ...gone('stack-duplicate', ['origin'], 'a origem aparece no título'),
    ...gone('stack-duplicate', ['only', 'singles'], 'só se mostra o que precisa de decisão'),
    ...envGone('stack-duplicate'),
  } }),

  'stack-resume-duplicate': form('Retomar duplicação', 'ResumeDuplicateDialog.tsx', 'stacks', 'Stacks', 'dialog', 'Retomar', [sec('Retomar', [
    f('plan', 'Onde parou', 'preview', { value: 'Parou a copiar loja_db: sem espaço em srv-dois.\nFeito: preparar, criar volumes.\nFalta: copiar, aplicar.' }),
    interruption(),
    f('stage', 'Retomar a partir de', 'select', { options: ['Onde parou', 'Volumes', 'Aplicar', 'Verificar'], value: 'Onde parou', adv: true }),
  ])]),

  'stack-convert': form('Passar a gerir a stack no KaxaFirme', 'ConvertStackDialog.tsx', 'stack-details', 'Stacks', 'dialog', 'Converter e arrancar', [sec('Conversão', [
    f('plan', 'O que vai acontecer', 'preview', { value: 'Compose reconstruído a partir dos containers\nRecriados: api, db · Mantidos: loja_db\nDiferença: a porta 8080 foi juntada à mão e mantém-se' }),
    f('ackDowntime', 'Aceito que a stack pare e use a definição acima', 'switch', { req: true, value: false, from: ['ackReconstruction', 'ackDrift'] }),
  ])], { intro: 'Só é preciso para editar o Compose e as variáveis aqui. Os volumes não são apagados.', danger: true, gone: {
    ...gone('stack-convert', ['optional'], 'passa ao texto de abertura'), ...gone('stack-convert', ['typed'], 'não há perda de dados'),
  } }),

  'stack-import': form('Importar stacks', 'ImportStackDialog.tsx', 'stacks', 'Stacks', 'dialog', 'Importar', [sec('Stacks encontradas', [
    f('search', 'Procurar', 'text', { placeholder: 'Stack ou servidor' }),
    f('found', 'Stacks por importar', 'picker', { options: ['blog · srv-exemplo · Portainer', 'crm · srv-exemplo · origem desconhecida'] }),
    f('environment', 'Ambiente', 'picker', { options: ['Produção', 'Testes'], value: 'Produção' }),
    f('serverFilter', 'Servidor', 'select', { options: ['Todos', 'srv-exemplo'], value: 'Todos', adv: true }),
  ])], { gone: {
    ...gone('stack-import', ['project'], 'é a origem «Projeto comprimido» em Nova stack'),
    ...gone('stack-import', ['refresh'], 'passa a botão ao lado da lista'),
    ...gone('stack-import', ['snap'], 'os snapshots têm a sua própria lista'),
  } }),

  'snapshot-create': form('Criar snapshot da stack', 'CreateSnapshotDialog.tsx', 'stack-details', 'Cópias', 'dialog', 'Criar snapshot', [sec('Snapshot', [
    f('name', 'Nome', 'text', { req: true, value: 'loja-api · 2027-01-01 10:00' }),
    interruption(),
    f('includeImages', 'Incluir as imagens', 'switch', { value: false }),
    f('description', 'Descrição', 'textarea', { adv: true }),
  ])]),

  'snapshot-import': form('Importar snapshot', 'ImportSnapshotDialog.tsx', 'stacks', 'Cópias', 'dialog', 'Importar snapshot', [sec('Snapshot', [
    f('file', 'Ficheiro do snapshot (.snapshot.tar)', 'file', { req: true }),
    f('server', 'Guardar no servidor', 'select', { req: true, options: ['Esta instalação', 'srv-exemplo'], value: 'Esta instalação' }),
    f('name', 'Nome', 'text', { placeholder: 'Usa o nome do ficheiro', adv: true }),
    f('aviso', '', 'info', { value: 'O ficheiro pode trazer variáveis com segredos: importe só de uma origem de confiança.' }),
  ])]),

  'snapshot-delete': confirm('Eliminar o snapshot «loja-api 2027-01-01»?', 'SnapshotsPanel.tsx', 'stacks', 'Cópias', 'Eliminar snapshot',
    'Os dados e a configuração guardados são apagados sem recuperação. As stacks já criadas a partir dele não mudam.',
    { danger: true, gone: gone('snapshot-delete', ['context', 'aviso'], 'passa ao texto') }, [typedName('loja-api')]),

  'stack-move-env': form('Mudar de ambiente', 'MoveStackEnvironmentDialog.tsx', 'stack-details', 'Ambientes', 'dialog', 'Mudar de ambiente', [sec('Destino', [
    f('environment', 'Novo ambiente', 'select', { req: true, options: ['Testes', 'Produção'] }),
    f('lists', 'Stacks que mudam', 'preview', { value: 'Mudam: loja-api, site\nFica: crm (o servidor não está em Testes)' }),
  ])], { was: ['stack-move-env', 'stacks-bulk-move-env'] }),

  'stack-relate': form('Stacks relacionadas', 'RelatedStacksBar.tsx', 'stack-details', 'Stacks', 'dialog', 'Guardar relações', [sec('Relações', [
    f('add', 'Juntar stack', 'picker', { options: ['loja-api-dev'], placeholder: 'Procurar stack' }),
    f('related', 'Relacionadas', 'list', { columns: ['Stack'], value: [['loja-api-test']] }),
  ])], { intro: 'As relações ficam guardadas só neste navegador.', edit: true }),

  'portainer-finish': confirm('Concluir a migração do Portainer?', 'FinishPortainerMigrationDialog.tsx', 'stack-details', 'Integrações', 'Concluir migração',
    'Os containers de loja-api ficam como estão. Da próxima vez que aplicar, são recriados a partir dos ficheiros do KaxaFirme.',
    { gone: gone('portainer-finish', ['ack'], 'o texto já o diz e o botão confirma') },
    [f('plan', 'O que muda', 'preview', { value: 'Código passa a vir de org/loja-api, branch main\nO Portainer deixa de aplicar esta stack' })]),

  'portainer-adopt': form('Adotar stacks do Portainer', 'PortainerAdoptionDialog.tsx', 'settings', 'Integrações', 'dialog', 'Adotar stacks', [sec('Stacks', [
    f('stacks', 'Stacks', 'multi', { options: ['blog · pronta', 'crm · parada, é recriada ao iniciar'] }),
  ])]),

  'stack-cicd-settings': form('Aplicar automaticamente (CI/CD)', 'StackCicd.tsx', 'stack-details', 'Integrações', 'dialog', 'Guardar CI/CD', [sec('CI/CD', [
    f('enabled', 'Aplicar quando houver novidades', 'switch', { value: true }),
    f('poll', 'Verificar a cada', 'select', { options: ['Só por webhook', '1 minuto', '5 minutos', '15 minutos', '1 hora'], value: '5 minutos', when: ['enabled', true] }),
    f('hookUrl', 'URL do webhook', 'preview', { value: 'https://kx.example.com/hooks/exemplo', when: ['enabled', true] }),
    f('secret', 'Segredo do webhook', 'preview', { value: '••••••••', adv: true }),
  ])], { intro: 'Segue os commits da branch ou as versões novas das imagens.', edit: true, was: ['stack-cicd-enable', 'stack-cicd-settings'], gone: {
    ...gone('stack-cicd-enable', ['kind'], 'passa ao texto de abertura'),
    ...gone('stack-cicd-settings', ['state', 'runs'], 'ficam no separador CI/CD, com os botões de verificar e aplicar'),
  } }),

  'stack-cicd-disable': confirm('Desativar o CI/CD de loja-api?', 'StackCicd.tsx', 'stack-details', 'Integrações', 'Desativar CI/CD',
    'As novidades deixam de ser aplicadas e o histórico de execuções é apagado. A stack continua a funcionar.',
    { gone: gone('stack-cicd-disable', ['context'], 'passa ao texto') }),
  'stack-cicd-rotate': confirm('Gerar um novo segredo?', 'StackCicd.tsx', 'stack-details', 'Integrações', 'Gerar segredo',
    'Os webhooks de loja-api com o segredo atual deixam de ser aceites até os atualizar.',
    { gone: gone('stack-cicd-rotate', ['context'], 'passa ao texto') }),

  'stack-backup-plan-remove': confirm('Remover a regra de cópia «diária»?', 'StackBackupPlans.tsx', 'stack-details', 'Regras de cópia', 'Remover regra',
    'loja-api deixa de ser copiada por esta regra. As cópias já feitas ficam guardadas.',
    { gone: { ...gone('stack-backup-plan-remove', ['context'], 'passa ao texto'), ...gone('stack-backup-plan-remove', ['typed'], 'não há perda de dados') } }),

  'stack-infra-confirm': confirm('Mudar onde correm os serviços de loja-api?', 'shared-services/StackInfraPanel.tsx', 'stack-details', 'Serviços partilhados', 'Parar e migrar',
    'loja-api para enquanto os dados são copiados e volta a arrancar. Se falhar, fica como estava; ao voltar a isolar, os dados antigos do volume são substituídos pelos atuais.',
    { danger: true, was: ['stack-infra-migrate-confirm'], gone: { ...gone('stack-infra-migrate-confirm', ['context'], 'passa ao texto'), ...gone('stack-infra-migrate-confirm', ['typed'], 'os dados são copiados, não se perdem') } }),

  'resources-remove': confirm('Remover os recursos escolhidos?', 'pages/StackDetails.tsx', 'stack-details', 'Stacks', 'Remover recursos',
    'Os containers escolhidos em loja-api são removidos e os serviços deixam de responder. Os volumes só são apagados se o pedir, sem recuperação.',
    { danger: true, gone: gone('resources-remove', ['context'], 'passa ao texto') },
    [f('volumes', 'Apagar também os volumes escolhidos', 'switch', { value: false }), typedName('loja-api', { when: ['volumes', true] })]),

  'image-pull-recreate': confirm('Descarregar a imagem e recriar loja-api-1?', 'StackInspect.tsx', 'stack-details', 'Imagens', 'Recriar container',
    'O serviço fica indisponível por instantes. Os volumes mantêm-se.',
    { danger: true, gone: { ...gone('image-pull-recreate', ['context'], 'passa ao texto'), ...gone('image-pull-recreate', ['typed'], 'não há perda de dados') } }),

  'env-resolver': form('Preencher o .env do projeto', 'env-resolver/EnvResolver.tsx', 'env-resolver', 'Variáveis', 'steps', 'Gravar ficheiro', [
    sec('Variáveis', [
      f('stage', 'Stage', 'choice', { options: ['.env.dev', '.env.prod'], value: '.env.dev' }),
      env({ from: [...envFrom, 'extras', 'search'] }),
      f('paste', 'Colar bloco de variáveis', 'code', { placeholder: 'APP_ENV=development', adv: true }),
    ]),
    sec('Rever', [
      f('diff', 'O que muda no ficheiro', 'preview', { from: ['networks'], value: '+ LOG_LEVEL\n~ APP_URL\nA rede loja_default é criada ao gravar.' }),
      f('gitignore', '', 'info', { value: 'O Git não ignora este ficheiro: junte .env.* ao .gitignore antes de enviar código.' }),
    ]),
  ], { was: ['env-resolver', 'env-resolver-save'], gone: {
    ...gone('env-resolver', ['project'], 'passa ao cabeçalho da página'),
    ...gone('env-resolver', ['status'], 'contador no rodapé'),
    ...templateGone('env-resolver'),
    ...gone('env-resolver', ['templateFile'], 'o ficheiro de exemplo é lido da pasta do projeto'),
    ...gone('env-resolver-save', ['after'], 'passa a mensagem depois de gravar'),
  } }),
});
})();
