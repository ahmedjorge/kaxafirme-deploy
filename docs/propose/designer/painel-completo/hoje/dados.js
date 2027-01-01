// Formulários, diálogos e confirmações da área «dados» (Targets, Backups, Destinos, Definições, Segurança).
// Valores de exemplo; nenhum é real. Formato em ../inventario/FORMATO.md.
(() => {
  const SERVERS = ['Esta instalação', 'srv-exemplo-1', 'srv-exemplo-2'];
  const EXECUTORS = ['Agente local (esta instalação)', 'srv-exemplo-1', 'srv-exemplo-2'];
  const CRON = ['Todos os dias', 'A cada 6 horas', 'Semanal', 'Mensal', 'Expressão cron'];
  const COMPRESSION = ['Nenhuma', 'Baixa', 'Média', 'Alta'];
  const DURATIONS = ['1 hora', '4 horas', '24 horas', '3 dias', '7 dias', '30 dias'];

  const f = (id, label, type = 'text', more = {}) => ({ id, label, type, ...more });
  const form = (title, src, page, group, layout, submit, fields, more = {}) => ({
    title, src, page, group, layout, submit, danger: false,
    steps: Array.isArray(fields) && fields[0]?.fields ? fields : [{ title, fields }],
    ...more,
  });
  const confirm = (title, src, page, group, submit, text, more = {}, typed) => form(
    title, src, page, group, 'confirm', submit,
    [f('aviso', 'O que acontece', 'info', { value: text }),
      ...(typed ? [f('typed', `Para confirmar, escreva ${typed}`, 'text', { req: true, value: '', hint: 'Escreva ou cole o texto acima' })] : [])],
    more,
  );

  const snapshotFields = (extra = {}) => [
    f('snapName', 'Nome do snapshot', 'text', { value: '{stack} {date} {time}', hint: 'Máx. 120. Em regra: «Nome de cada snapshot»; aceita {stack} {rule} {date} {time}', ...extra }),
    f('snapDescription', 'Descrição (opcional)', 'textarea', { value: '', hint: 'Máx. 500, ex.: antes da migração', ...extra }),
    f('snapContent', 'Volumes e configuração incluídos', 'info', { value: 'Volumes da stack e a configuração guardada', ...extra }),
    f('interruption', 'Durante a criação dos arquivos', 'choice', { options: ['Sem interrupção', 'Interromper a stack', 'Interromper todos os serviços'], value: 'Interromper a stack', hint: '«Interromper a stack» é a recomendada; cada opção traz um aviso próprio', ...extra }),
    f('allowShared', 'Permitir cópia inconsistente de volumes partilhados.', 'switch', { value: false, hint: 'Só no editor de regra, quando interrompe a stack', ...extra }),
  ];

  const logicalFields = (when) => [
    f('method', 'Método de backup', 'select', { options: ['Dump da base de dados', 'Dump de dados (bases, esquemas, tabelas, utilizadores)', 'pg_dumpall (todas as bases)', 'pg_dump só do esquema', 'mysqldump (todas as bases)', 'mysqldump só do esquema', 'mongodump (todas as bases)', 'mongodump com oplog (replica set)'], value: 'Dump da base de dados', when }),
    f('database', 'Base de dados', 'select', { options: ['Base por omissão do container', 'app_exemplo'], value: 'Base por omissão do container', when }),
    f('content', 'Conteúdo', 'select', { options: ['Estrutura e dados', 'Só dados', 'Só estrutura'], value: 'Estrutura e dados', when, hint: 'Não aparece em MongoDB' }),
    f('clean', 'Incluir DROP antes de criar (--clean --if-exists)', 'switch', { value: false, when, hint: 'Só PostgreSQL' }),
    f('flags', 'Flags personalizadas (opcional)', 'text', { value: '', when, adv: true }),
    f('pgObjects', 'Dump de dados do PostgreSQL (bases, esquemas, tabelas)', 'picker', { options: ['app_exemplo', 'app_exemplo.public', 'app_exemplo.public.clientes'], value: [], when, hint: 'Árvore com contador e «Filtrar por nome…»' }),
    f('pgUsers', 'Utilizadores e grupos', 'multi', { options: ['app (super)', 'leitura (grupo)'], value: [], when }),
    f('pgDataOnly', 'Só dados (sem estrutura)', 'switch', { value: false, when }),
    f('pgFlags', 'Flags do pg_dump', 'text', { value: '', when, adv: true }),
    f('script', 'Script', 'code', { value: '#!/bin/sh\n# dump predefinido', when, adv: true, hint: 'Máx. 32768 caracteres' }),
  ];

  Object.assign(window.FORMS ||= {}, {
    // ---------- Targets ----------
    'target': form('Novo Backup / Editar Backup', 'TargetDialog.tsx + TargetWizard.tsx', 'targets', 'Targets', 'steps', 'Guardar plano', [
      { title: 'Origem dos Dados', fields: [
        f('executor', 'Agente executor', 'select', { options: EXECUTORS, value: EXECUTORS[0], hint: 'Bloqueado ao editar; um servidor remoto abre o assistente do agente' }),
        f('name', 'Nome Identificador', 'text', { req: true, value: 'Base de dados exemplo', hint: 'Ex: Base de Dados Produção' }),
        f('kind', 'Tipo de Recurso', 'select', { options: ['Volume Docker', 'Container', 'PostgreSQL', 'MySQL', 'Snapshot do Servidor', 'Bindnet (só ao editar)'], value: 'Volume Docker' }),
        f('server', 'Servidor', 'select', { options: SERVERS, value: SERVERS[0], req: true }),
        f('volume', 'Nome do Volume Docker', 'select', { options: ['app_dados', 'outro (texto livre)'], value: 'app_dados', when: ['kind', 'Volume Docker'], hint: 'Use Sincronizar no servidor/stack para preencher esta lista.' }),
        f('volumeHint', 'Aviso', 'info', { value: 'A cópia de um volume não garante a consistência de uma base de dados em execução.', when: ['kind', 'Volume Docker'] }),
        f('container', 'Nome do Container', 'text', { value: 'app-exemplo', when: ['kind', 'Container'] }),
        f('dbAccess', 'Modo de acesso à base de dados', 'choice', { options: ['Connection string / porta acessível', 'Executar dentro do container'], value: 'Executar dentro do container', when: ['kind', ['PostgreSQL', 'MySQL']] }),
        f('connection', 'Connection string', 'text', { value: 'postgres://usuario:***@db.example.com:5432/app', when: ['dbAccess', 'Connection string / porta acessível'], hint: 'Campo de texto simples: a senha fica visível' }),
        f('dbContainer', 'Container da base de dados', 'text', { value: 'app-db', when: ['dbAccess', 'Executar dentro do container'] }),
        f('script', 'Script executado dentro do container', 'code', { value: '#!/bin/sh\npg_dumpall', when: ['dbAccess', 'Executar dentro do container'], hint: 'O script é executado como administrador Docker. Revise-o antes de guardar.' }),
        f('command', 'Comando efetivo', 'preview', { value: 'docker exec app-db sh -c "..."', when: ['dbAccess', 'Executar dentro do container'] }),
        f('snapPaths', 'Caminhos do Snapshot', 'textarea', { value: '/etc\n/opt\n/srv\n/home\n/var/lib', when: ['kind', 'Snapshot do Servidor'], hint: 'Um por linha' }),
        f('snapStack', 'Snapshot Restaurável da Stack (nome)', 'text', { value: '', when: ['kind', 'Snapshot do Servidor'], hint: 'Alternativa aos caminhos' }),
        f('test', 'Testar origem', 'preview', { value: 'Origem testada', hint: '«Próximo» obriga ao teste' }),
      ] },
      { title: 'Agendamento', fields: [
        f('schedule', 'Frequência', 'choice', { options: CRON, value: 'Todos os dias' }),
        f('cron', 'Expressão cron', 'text', { value: '0 0 * * *', hint: 'Mostra «Corre: ...» ou «Agenda inválida»' }),
        f('retention', 'Retenção de Dados (número de cópias a manter)', 'number', { value: 7, hint: '1 a 3650' }),
        f('compression', 'Compressão', 'choice', { options: COMPRESSION, value: 'Média' }),
        f('restoreTest', 'Testar o restauro após cada backup', 'switch', { value: true, hint: 'Container temporário isolado' }),
      ] },
      { title: 'Destinos', fields: [
        f('bucket', 'Bucket exclusivo', 'text', { value: '', hint: 'Minúsculas. Se vazio, usa o bucket padrão do storage.' }),
        f('folder', 'Pasta / grupo de volumes', 'text', { value: '' }),
        f('replicateAll', 'Replicar em todos os destinos locais', 'switch', { value: true, hint: 'Marcado quando não se escolhe nenhum' }),
        f('agentStorages', 'Storages do agente', 'select', { options: SERVERS, value: SERVERS[0] }),
        f('groupFilter', 'Filtrar destinos por grupo', 'select', { options: ['Todos', 'Grupo exemplo'], value: 'Todos', hint: 'Só servidor remoto com grupos' }),
        f('destinations', 'Destinos selecionados', 'multi', { options: ['Arquivo S3 (s3.example.com · backups)', 'MinIO interno (192.0.2.10 · kaxafirme)'], value: [], hint: 'Referências de outro agente têm «Remover»' }),
      ] },
    ], { edit: true }),

    'target-agent': form('Novo / Editar target (agente)', 'AgentTargetDialog.tsx', 'targets', 'Targets', 'steps', 'Guardar plano', [
      { title: 'Origem dos Dados', fields: [
        f('executor', 'Agente executor', 'select', { options: EXECUTORS, value: 'srv-exemplo-1', hint: 'Bloqueado ao editar' }),
        f('name', 'Nome Identificador', 'text', { req: true, value: 'Base de dados exemplo' }),
        f('kind', 'Tipo de Recurso', 'select', { options: ['Volume Docker', 'Container', 'PostgreSQL', 'MySQL', 'MongoDB', 'pgBackRest', 'Backup físico', 'Snapshot da stack'], value: 'PostgreSQL' }),
        f('source', 'Origem (volume ou container)', 'text', { req: true, value: 'app-db', hint: 'Com sugestões; em snapshot é a lista «Stack associada»' }),
        f('stack', 'Stack associada', 'text', { value: '', hint: 'Opcional. A associação identifica a aplicação protegida; não altera a origem do backup.' }),
        ...logicalFields(['kind', ['PostgreSQL', 'MySQL', 'MongoDB']]),
        f('physical', 'Backup físico', 'select', { options: ['Percona XtraBackup', 'MariaDB Backup', 'Redis RDB', 'Valkey RDB', 'KeyDB RDB'], value: 'Percona XtraBackup', when: ['kind', 'Backup físico'] }),
        f('physicalMode', 'Modo do backup físico', 'choice', { options: ['Completo', 'Diferencial', 'Incremental'], value: 'Completo', when: ['kind', 'Backup físico'] }),
        f('pgbackrestMode', 'Modo pgBackRest', 'choice', { options: ['completo', 'diferencial', 'incremental'], value: 'incremental', when: ['kind', 'pgBackRest'] }),
        ...snapshotFields({ when: ['kind', 'Snapshot da stack'] }),
      ] },
      { title: 'Agendamento', fields: [
        f('schedule', 'Frequência', 'choice', { options: CRON, value: 'Expressão cron' }),
        f('cron', 'Expressão cron', 'text', { value: '0 2 * * *' }),
        f('retention', 'Retenção em dias', 'number', { value: 7, hint: 'Em pgBackRest: «Backups completos preservados»' }),
        f('compression', 'Compressão', 'choice', { options: COMPRESSION, value: 'Média' }),
        f('enabled', 'Ativar agendamento no agente', 'switch', { value: false, hint: 'Vem desligado em targets novos' }),
        f('restoreTest', 'Testar o restauro após cada backup', 'switch', { value: true, hint: 'Avisa quando o agente não suporta' }),
      ] },
      { title: 'Destinos', fields: [
        f('stackNote', 'Destino do snapshot', 'info', { value: 'Os snapshots são guardados no servidor da stack, sem destino S3.', when: ['kind', 'Snapshot da stack'] }),
        f('destination', 'Destino onde este servidor guardará o backup', 'select', { req: true, options: ['Arquivo S3', 'MinIO interno'], value: 'Arquivo S3' }),
        f('pgbackrestPanel', 'Preparação do pgBackRest', 'info', { value: 'Estado e «Preparar PostgreSQL» (ver pgbackrest-prepare)', when: ['kind', 'pgBackRest'] }),
      ] },
    ], { edit: true }),

    'target-agent-details': form('Detalhes do target', 'AgentTargetsPanel.tsx', 'targets', 'Targets', 'dialog', 'Fechar', [
      f('origin', 'Origem', 'info', { value: 'Stack: loja · volume app_dados' }),
      f('schedule', 'Agendamento', 'info', { value: 'Agendamento ativo no servidor. / desativado: os ficheiros anteriores continuam disponíveis.' }),
      f('runs', 'Execuções recentes (25)', 'list', { columns: ['Estado', 'Data', 'Fase', 'Bytes', 'Teste de restauro', 'Erro'], value: [['Concluído', '2027-01-01 02:00', 'Backup concluído', '120 MB', 'OK', '']] }),
    ]),

    'target-cancel': confirm('Cancelar backup?', 'Targets.tsx, AgentTargetsPanel.tsx', 'targets', 'Targets', 'Cancelar backup', 'Local: «A tarefa de backup de "X" será cancelada imediatamente. Esta ação não pode ser desfeita.», saída «Manter tarefa». Agente: «A execução atual será interrompida.»'),
    'target-remove': confirm('Remover target?', 'Targets.tsx', 'targets', 'Targets', 'Remover target', 'O target deixará de executar backups. O histórico existente não será apagado automaticamente.', { danger: true }, 'o nome do target'),
    'targets-remove': confirm('Remover targets?', 'Targets.tsx', 'targets', 'Targets', 'Remover targets', 'N targets serão removidos.', { danger: true }, 'CONFIRMAR'),
    'target-agent-remove': confirm('Remover target (agente)', 'AgentTargetsPanel.tsx', 'targets', 'Targets', 'Remover', 'Remova primeiro os ficheiros associados. Esta ação remove o plano e o histórico de execuções.', { danger: true }, 'o nome do target'),
    'targets-agent-remove': confirm('Remover targets (agente)', 'AgentTargetsPanel.tsx', 'targets', 'Targets', 'Remover targets', 'Remova primeiro os ficheiros associados. Esta ação remove o plano e o histórico de execuções.', { danger: true }, 'a lista dos nomes'),

    // ---------- Janelas globais de backup ----------
    'backup-instant': form('Backup instantâneo', 'backup-plan/BackupActionProvider.tsx + RuleEditor.tsx', 'targets', 'Planos de backup', 'page', 'Iniciar backup', [
      f('context', 'Servidor · recurso', 'info', { value: 'srv-exemplo-1 · app-db (1 de 1). Esta execução não altera regras nem agendas existentes.' }),
      f('executor', 'Agente executor', 'select', { options: EXECUTORS, value: EXECUTORS[0] }),
      f('rule', 'Modalidade e opções', 'info', { value: 'Os campos de «backup-rule» em modo compacto. No agente cria um target permanente desativado e executa-o.' }),
    ]),

    'backup-plan': form('Novo / Editar plano de backup', 'backup-plan/PlanWizard.tsx', 'targets', 'Planos de backup', 'steps', 'Guardar plano de backup', [
      { title: 'Plano', fields: [
        f('executor', 'Agente executor', 'select', { options: EXECUTORS, value: EXECUTORS[0] }),
        f('name', 'Nome do plano', 'text', { req: true, value: 'Base de dados — diário' }),
        f('description', 'Descrição (opcional)', 'textarea', { value: '' }),
        f('schedule', 'Agenda predefinida', 'choice', { options: CRON, value: 'Todos os dias' }),
        f('active', 'Plano ativo', 'switch', { value: true, hint: 'Um plano inativo fica guardado mas não corre.' }),
      ] },
      { title: 'Regras', fields: [
        f('rules', 'Regras do plano', 'list', { columns: ['Regra', 'Resumo', 'Destino', 'Editar / Duplicar / Remover'], value: [['app-db', 'Dump · diário · 7 dias', 'Arquivo S3', '']], hint: '«Adicionar regra» abre backup-rule; remover não pede confirmação; mostra «Sem destino»' }),
      ] },
      { title: 'Revisão', fields: [
        f('review', 'Resumo do plano e das regras', 'preview', { value: '1 regra · Todos os dias · com «Editar» por regra' }),
      ] },
    ], { edit: true }),

    'backup-rule': form('Regra de backup', 'backup-plan/RuleEditor.tsx, RuleEditDialog.tsx', 'targets', 'Planos de backup', 'steps', 'Guardar regra', [
      { title: 'O que proteger', fields: [
        f('kind', 'Tipo', 'choice', { options: ['Container', 'Volume', 'Snapshot da stack'], value: 'Container' }),
        f('resource', 'Container / Volume', 'picker', { req: true, options: ['app-db', 'app_dados'], value: 'app-db', hint: 'Pesquisável; mostra «Reconhecido como X»', when: ['kind', ['Container', 'Volume']] }),
        f('dbContainer', 'Container da base de dados', 'select', { options: ['app-db'], value: 'app-db', when: ['kind', 'Volume'], hint: 'Quando o método é um dump' }),
      ] },
      { title: 'Snapshot / pgBackRest / Preparação / Recursos / Script', fields: [
        f('method', 'Como fazer o backup', 'select', { options: ['Backup do container', 'Volume Docker', 'pgBackRest completo', 'pgBackRest diferencial', 'pgBackRest incremental', 'Dump de dados (bases, esquemas, tabelas, utilizadores)', 'Dump da base de dados', 'pg_dumpall (todas as bases)', 'pg_dump só do esquema', 'mysqldump (todas as bases)', 'mysqldump só do esquema', 'Físico (XtraBackup, MariaDB Backup, Redis/Valkey/KeyDB RDB)', 'mongodump (todas as bases)', 'mongodump com oplog (replica set)', 'Dump de uma base'], value: 'Dump da base de dados', hint: 'Opções apresentadas em botões de rádio; RDB pede REDISCLI_AUTH e o físico /etc/kaxafirme/physical-backup.cnf' }),
        ...logicalFields(undefined).filter((x) => x.id !== 'method'),
        ...snapshotFields({ when: ['kind', 'Snapshot da stack'] }),
      ] },
      { title: 'Política e destino', fields: [
        f('name', 'Nome da regra', 'text', { value: 'app-db' }),
        f('active', 'Regra ativa', 'switch', { value: true }),
        f('restoreTest', 'Testar o restauro após cada backup', 'switch', { value: true }),
        f('destination', 'Destino', 'picker', { options: ['Arquivo S3', 'MinIO interno'], value: 'Arquivo S3' }),
        f('storageGroup', 'Grupo de armazenamento (opcional)', 'select', { options: ['Nenhum', 'Grupo exemplo'], value: 'Nenhum', hint: 'Só local' }),
        f('scheduleSource', 'Agenda', 'choice', { options: ['Do plano', 'Própria'], value: 'Do plano' }),
        f('cron', 'Agenda própria', 'text', { value: '0 0 * * *', when: ['scheduleSource', 'Própria'] }),
        f('retention', 'Retenção', 'number', { value: 7, hint: 'Rótulo muda: dias, backups completos ou versões preservadas' }),
        f('compression', 'Compressão', 'choice', { options: COMPRESSION, value: 'Média' }),
      ] },
    ], { edit: true }),

    'pgbackrest-prepare': confirm('Preparar / Reconfigurar PostgreSQL (pgBackRest)', 'backup-plan/PgbackrestPanel', 'targets', 'Planos de backup', 'Confirmar e preparar', 'Mostra «pgBackRest instalado», «Arquivo de WAL ativo», «Repositório criado» e contagens. O container será REINICIADO.', { danger: true }, 'o nome do container'),

    'db-download': form('Descarregar dados', 'DatabaseDownloadDialog.tsx, DumpOptionsPanel.tsx, PostgresObjectPicker.tsx', 'targets', 'Bases de dados', 'page', 'Descarregar', [
      f('tab', 'Formato da saída', 'choice', { options: ['Backup (dump)', 'Dados CSV / JSON'], value: 'Backup (dump)' }),
      f('scope', 'O que descarregar', 'select', { options: ['Todas as bases de dados', 'Uma base de dados', 'Várias bases de dados', 'Objetos específicos'], value: 'Uma base de dados', when: ['tab', 'Backup (dump)'] }),
      f('databases', 'Bases de dados (com filtro)', 'multi', { options: ['app_exemplo', 'relatorios'], value: ['app_exemplo'], when: ['tab', 'Backup (dump)'] }),
      ...logicalFields(['tab', 'Backup (dump)']).filter((x) => !['method', 'script'].includes(x.id)),
      f('tables', 'Tabelas / coleções', 'picker', { options: ['clientes', 'encomendas'], value: [], when: ['tab', 'Backup (dump)'] }),
      f('users', 'Incluir utilizadores e permissões', 'switch', { value: false, when: ['tab', 'Backup (dump)'] }),
      f('gzip', 'Comprimir (gzip)', 'switch', { value: true, when: ['tab', 'Backup (dump)'] }),
      f('custom', 'Formato personalizado do pg_dump (-Fc, para pg_restore)', 'switch', { value: false, when: ['tab', 'Backup (dump)'] }),
      f('dataDb', 'Base de dados', 'select', { options: ['app_exemplo'], value: 'app_exemplo', when: ['tab', 'Dados CSV / JSON'] }),
      f('dataTable', 'Tabela / Coleção (com filtro)', 'select', { options: ['clientes'], value: 'clientes', when: ['tab', 'Dados CSV / JSON'] }),
      f('dataFormat', 'Formato', 'choice', { options: ['CSV', 'JSON'], value: 'CSV', when: ['tab', 'Dados CSV / JSON'] }),
      f('limit', 'Limite de linhas (opcional)', 'number', { value: '', hint: 'Vazio = «Todas»', when: ['tab', 'Dados CSV / JSON'] }),
    ]),

    'db-recovery': form('Verificar e recuperar base', 'DatabaseRecoveryDialog.tsx', 'targets', 'Bases de dados', 'dialog', 'Executar operação', [
      f('operation', 'Operação (depende do motor)', 'select', { options: ['Executar mongod --repair', 'Verificar com pg_amcheck', 'Reconstruir índices', 'Verificar AOF', 'Reparar AOF', 'Verificar RDB'], value: 'Verificar com pg_amcheck' }),
      f('aviso', 'Aviso', 'info', { value: 'A base pode ficar indisponível; confirme que existe cópia.' }),
      f('confirmName', 'Escreva o nome do container para confirmar', 'text', { req: true, value: '', when: ['operation', ['Executar mongod --repair', 'Reconstruir índices', 'Verificar AOF', 'Reparar AOF', 'Verificar RDB']] }),
    ], { danger: true }),

    // ---------- Backups ----------
    'backup-restore': form('Restaurar Backup', 'RestoreDialog.tsx', 'backups', 'Backups', 'dialog', 'Confirmar Restauro', [
      f('mode', 'Destino do restauro', 'choice', { options: ['Target original', 'Restaurar para volume diferente'], value: 'Target original', hint: 'Em backup físico a 2.ª é «Preparar noutro servidor»' }),
      f('volume', 'Volume destino / Regra de destino', 'select', { options: ['app_dados_copia'], value: 'app_dados_copia', when: ['mode', 'Restaurar para volume diferente'] }),
      f('preventive', 'Criar backup preventivo antes do restauro', 'switch', { value: true, hint: 'Não aparece em backup físico' }),
      f('aviso', 'Aviso', 'info', { value: 'O restauro sobrescreve dados. Sem confirmação escrita. Depois mostra progresso e registo, «Concluído» ou «Tentar Novamente».' }),
    ], { danger: true }),

    'backup-restore-upload': form('Restaurar por upload', 'RestoreDialog.tsx', 'backups', 'Backups', 'dialog', 'Restaurar Upload', [
      f('from', 'Origem', 'choice', { options: ['Ficheiro local', 'Link/URL'], value: 'Ficheiro local', hint: 'Com link o botão é «Restaurar Link»' }),
      f('target', 'Target de destino', 'select', { req: true, options: ['Volume app_dados', 'Container app-exemplo', 'PostgreSQL app', 'MySQL loja', 'Snapshot do servidor'], value: 'Volume app_dados', hint: 'MongoDB não aparece' }),
      f('file', 'Ficheiro de backup', 'file', { req: true, when: ['from', 'Ficheiro local'], hint: 'Limite 10 GB; aviso a partir de 2 GB' }),
      f('url', 'Link do backup', 'url', { req: true, value: 'https://files.example.com/backup.tar.gz', when: ['from', 'Link/URL'] }),
      f('aviso', 'Aviso', 'info', { value: 'O restauro sobrescreve os dados do destino.' }),
    ], { danger: true }),

    'backup-import': form('Importar backup', 'ImportBackupDialog.tsx', 'backups', 'Backups', 'dialog', 'Importar', [
      f('file', 'Ficheiro de backup', 'file', { req: true }),
      f('kind', 'Tipo de backup', 'select', { req: true, options: ['Volume Docker', 'Container', 'Dump PostgreSQL', 'Dump MySQL', 'Dump MongoDB'], value: 'Volume Docker' }),
      f('source', 'Nome do volume/container', 'text', { req: true, value: 'app_dados' }),
      f('server', 'Servidor', 'select', { req: true, options: SERVERS, value: SERVERS[0] }),
      f('storage', 'Armazenamento', 'select', { req: true, options: ['Arquivo S3', 'MinIO interno'], value: 'Arquivo S3' }),
      f('name', 'Nome (opcional)', 'text', { value: '', hint: 'Máx. 120' }),
    ]),

    'backup-delete': confirm('Eliminar backup?', 'Backups.tsx', 'backups', 'Backups', 'Eliminar backup', 'Isto vai remover o backup do histórico e dos destinos configurados.', { danger: true }, 'o nome do ficheiro'),
    'backups-delete': confirm('Eliminar backups selecionados?', 'Backups.tsx', 'backups', 'Backups', 'Eliminar N backup(s)', 'Isto vai remover N backup(s) do histórico e dos destinos configurados.', { danger: true }, 'CONFIRMAR'),
    'backup-agent-restore': confirm('Restaurar backup?', 'backup/AgentBackupsManager.tsx', 'backups', 'Backups', 'Restaurar', 'O backup será restaurado num volume novo neste servidor. Só para volume Docker e backup físico.', {}, 'o nome do ficheiro'),
    'backup-agent-delete': confirm('Eliminar backups?', 'backup/AgentBackupsManager.tsx', 'backups', 'Backups', 'Eliminar', 'Os ficheiros selecionados serão eliminados permanentemente do destino.', { danger: true }, 'o nome do ficheiro (um) ou CONFIRMAR (vários)'),

    'snapshot-import': form('Importar snapshot', 'SnapshotsPanel.tsx (ImportSnapshotDialog)', 'backups', 'Snapshots', 'dialog', 'Importar', [
      f('file', 'Ficheiro do snapshot (.tar)', 'file', { req: true }),
      f('server', 'Servidor onde guardar os arquivos', 'select', { req: true, options: SERVERS, value: SERVERS[0] }),
      f('name', 'Nome (opcional)', 'text', { value: '', hint: 'Máx. 120' }),
      f('aviso', 'Aviso', 'info', { value: 'O ficheiro pode trazer variáveis de ambiente; importe só de origem de confiança.' }),
    ]),
    'snapshot-delete': confirm('Eliminar snapshot', 'SnapshotsPanel.tsx', 'backups', 'Snapshots', 'Eliminar', 'Os arquivos dos volumes e a configuração guardada serão apagados do servidor. As stacks já criadas a partir dele deixam de poder repetir a cópia dos volumes.', { danger: true }, 'o nome do snapshot'),

    // ---------- Destinos ----------
    'storage': form('Configurar Novo Destino / Editar Armazenamento', 'Storage.tsx (StorageForm), backup/AgentStorageManager.tsx', 'storage', 'Destinos', 'dialog', 'Adicionar Armazenamento', [
      f('name', 'Nome do Destino', 'text', { req: true, value: 'Arquivo S3', hint: 'Ex: AWS S3 Produção' }),
      f('provider', 'Tipo de Provedor', 'choice', { options: ['MinIO', 'Amazon S3', 'Local / NAS'], value: 'MinIO', hint: 'No agente não há Local / NAS' }),
      f('endpoint', 'Endpoint', 'text', { value: 's3.example.com' }),
      f('bucket', 'Bucket / Pasta', 'text', { value: 'backups' }),
      f('accessKey', 'Access Key', 'text', { value: 'CHAVE-DE-EXEMPLO', hint: 'Também exigida em Local / NAS' }),
      f('secretKey', 'Secret Key', 'password', { value: '', hint: 'Ao editar: deixe as credenciais vazias para manter as atuais.' }),
      f('ssl', 'Usar SSL (HTTPS)', 'switch', { value: true, hint: 'Recomendado para endpoints públicos.' }),
      f('test', 'Testar conexão', 'preview', { value: 'Resultado do teste' }),
    ], { edit: true, intro: 'Hoje o formulário abre em linha no topo da página, não em janela.' }),
    'storage-delete': confirm('Eliminar armazenamento?', 'Storage.tsx, backup/AgentStorageManager.tsx', 'storage', 'Destinos', 'Eliminar armazenamento', 'Local: remove o destino da configuração; os ficheiros já guardados no provider não serão removidos automaticamente. Agente: remova primeiro os targets e ficheiros associados a este destino.', { danger: true }, 'o nome do destino'),
    'storage-group': form('Gestão de grupos de armazenamento', 'ResourceGroupsPanel.tsx', 'storage', 'Destinos', 'dialog', 'Guardar grupo', [
      f('groups', 'Grupos existentes', 'list', { columns: ['Nome', 'Storages', 'Editar / Remover'], value: [['Grupo exemplo', '2', '']] }),
      f('name', 'Nome', 'text', { req: true, value: 'Grupo exemplo' }),
      f('description', 'Descrição', 'textarea', { value: '' }),
      f('storages', 'Storages do grupo', 'multi', { options: ['Arquivo S3', 'MinIO interno'], value: ['Arquivo S3'] }),
    ], { edit: true }),
    'storage-group-delete': confirm('Remover grupo de storage?', 'ResourceGroupsPanel.tsx', 'storage', 'Destinos', 'Remover', 'Apenas o grupo será removido. Os destinos e os backups serão mantidos.', {}, 'o nome do grupo'),
    'minio-install': form('Preparar novo servidor MinIO / neste servidor', 'MinioInstallDialog.tsx', 'storage', 'Destinos', 'page', 'Usar dados no novo destino', [
      f('serverType', 'Tipo de servidor', 'choice', { options: ['Ubuntu com sudo (systemd)', 'Sem sudo (modo leve, apenas Bash)'], value: 'Ubuntu com sudo (systemd)' }),
      f('name', 'Nome no KaxaFirme', 'text', { value: 'MinIO exemplo' }),
      f('host', 'Domínio ou IP público', 'text', { value: '192.0.2.10', hint: 'Não aparece no agente' }),
      f('apiPort', 'Porta API/S3 no servidor', 'number', { value: 3154 }),
      f('consolePort', 'Porta do console', 'number', { value: 3155 }),
      f('bucket', 'Bucket', 'text', { value: 'kaxafirme' }),
      f('https', 'Endpoint público com HTTPS', 'switch', { value: false }),
      f('accessKey', 'Access Key', 'text', { value: 'GERADA', hint: '«Gerar novas»' }),
      f('secretKey', 'Secret Key', 'password', { value: '', hint: 'Gerada' }),
      f('command', 'Comando a executar no servidor', 'preview', { value: 'curl ... | bash  (inclui o segredo)' }),
    ]),
    'storage-files': form('Ficheiros em {destino}', 'StorageFilesDialog.tsx', 'storage', 'Destinos', 'page', 'Fechar', [
      f('summary', 'Resumo', 'info', { value: 'Servidor · Bucket · Pasta · N itens · tamanho' }),
      f('bucket', 'Bucket', 'select', { options: ['(padrão) backups'], value: '(padrão) backups' }),
      f('filter', 'Filtrar ficheiros...', 'text', { value: '' }),
      f('files', 'Ficheiros e pastas', 'list', { columns: ['Ficheiro', 'Tamanho', 'Alterado', 'Ações: Descarregar, Link temporário 1h, Remover, Abrir'], value: [['pasta/', '-', '-', 'Abrir']], hint: 'Caminho, «Subir», «Atualizar», selecionar todos, limpar, descarregar e eliminar seleção' }),
    ]),
    'storage-files-delete': confirm('Eliminar itens selecionados?', 'StorageFilesDialog.tsx', 'storage', 'Destinos', 'Eliminar itens', 'N item(ns), incluindo todo o conteúdo das pastas selecionadas, serão eliminados permanentemente.', { danger: true }, 'CONFIRMAR'),
    'storage-file-remove': confirm('Remover ficheiro?', 'StorageFilesDialog.tsx', 'storage', 'Destinos', 'Remover ficheiro', 'O ficheiro será removido do armazenamento.', { danger: true }, 'o nome do ficheiro'),

    // ---------- Definições ----------
    'alert-email': form('Emails para alertas gerais', 'AlertContacts.tsx', 'settings', 'Alertas', 'dialog', 'Adicionar', [
      f('list', 'Contactos', 'tags', { value: ['operacoes@example.com'], hint: '«Remover» não pede confirmação' }),
      f('email', 'Email', 'email', { req: true, value: 'operacoes@example.com' }),
    ]),
    'alert-phone': form('Participantes do grupo WhatsApp', 'AlertContacts.tsx', 'settings', 'Alertas', 'dialog', 'Adicionar', [
      f('list', 'Números', 'tags', { value: [], hint: 'Guarda e sincroniza o grupo de imediato' }),
      f('phone', 'Número', 'text', { req: true, value: '2390000000', hint: '8 a 15 dígitos' }),
    ]),
    'alert-whatsapp': form('Ligação WhatsApp', 'Settings.tsx', 'settings', 'Alertas', 'dialog', 'Mostrar QR', [
      f('apiKey', 'Chave API', 'info', { value: 'Pronta / em falta: configure WHATSAPP_API_KEY no servidor' }),
      f('state', 'Estado', 'info', { value: 'Desligado; botões «Atualizar ligação» e «Sincronizar grupo»' }),
      f('qr', 'QR e «Código de ligação»', 'preview', { value: '(imagem QR)' }),
    ]),
    'temp-cleanup-old': confirm('Limpar temporários antigos agora?', 'Settings.tsx', 'settings', 'Sistema', 'Executar limpeza', 'Serão removidos apenas temporários sem atividade há mais de 24 horas.'),
    'temp-cleanup-idle': confirm('Limpar temporários inativos agora?', 'Settings.tsx', 'settings', 'Sistema', 'Limpar inativos', 'Remove temporários recentes sem atividade. Preserva backups e restauros ativos, marcadores recentes e ficheiros alterados nos últimos 30 minutos.', { danger: true }, 'LIMPAR'),
    'error-reporting': form('Reporte de erros nos logs', 'Settings.tsx', 'settings', 'Segurança', 'dialog', 'Guardado automaticamente', [
      f('mode', 'Modo', 'choice', { options: ['Automático', 'Manual'], value: 'Automático', hint: 'Fica só neste navegador' }),
    ]),
    'environment': form('Novo / Editar ambiente', 'settings/EnvironmentsSettings.tsx', 'settings', 'Ambientes', 'dialog', 'Guardar ambiente', [
      f('name', 'Nome do ambiente', 'text', { req: true, value: 'Produção exemplo', hint: 'Máx. 100' }),
      f('color', 'Cor do ambiente', 'text', { value: '#65a30d', hint: 'Seletor de cor, «Gerar outra cor», pré-visualização' }),
      f('parent', 'Ambiente principal', 'select', { options: ['Raiz', 'Clientes'], value: 'Raiz', hint: 'Bloqueado no ambiente por omissão' }),
      f('aggregate', 'Mostrar as stacks das ramificações', 'switch', { value: false, hint: 'Na raiz ou com subambientes' }),
      f('allowEmpty', 'Permitir entrar sem stacks', 'switch', { value: false, hint: 'Na raiz ou com subambientes' }),
      f('servers', 'Servidores do ambiente', 'multi', { options: SERVERS, value: [SERVERS[0]] }),
    ], { edit: true }),
    'environment-merge': form('Mesclar ambiente', 'settings/EnvironmentsSettings.tsx', 'settings', 'Ambientes', 'dialog', 'Mesclar', [
      f('target', 'Ambiente de destino', 'select', { req: true, options: ['Clientes'], value: 'Clientes', hint: 'O ambiente de origem é eliminado; sem confirmação escrita' }),
    ], { danger: true }),
    'environment-delete': confirm('Eliminar / Ocultar ambiente', 'settings/EnvironmentsSettings.tsx', 'settings', 'Ambientes', 'Eliminar', 'Só é possível eliminar ambientes sem stacks e sem subambientes. Um ambiente recebido é ocultado.', { danger: true }),
    'environment-shared': form('Ambientes partilhados', 'settings/SharedEnvironments.tsx', 'settings', 'Ambientes', 'dialog', 'Mesclar', [
      f('pending', 'Pendentes e ocultos', 'list', { columns: ['Ambiente', 'Ação'], value: [['Partilhado exemplo', 'Mesclar / Ocultar / Mostrar']], hint: '«Sincronizar» no topo; ocultar não pede confirmação' }),
      f('target', 'Ambiente de destino', 'select', { options: ['Clientes'], value: 'Clientes' }),
    ]),
    'api-token': form('Emitir token', 'settings/ApiTokensSettings.tsx', 'settings', 'Tokens de API', 'dialog', 'Emitir token', [
      f('name', 'Nome', 'text', { req: true, value: 'integracao-exemplo', hint: 'Máx. 100' }),
      f('days', 'Validade em dias', 'number', { value: 90, hint: '1 a 365' }),
      f('permissions', 'Permissões', 'multi', { options: ['servers:view', 'backups:view', 'stacks:view'], value: [], hint: 'Identificadores técnicos; só as do próprio utilizador' }),
    ]),
    'api-token-issued': form('Token emitido', 'settings/ApiTokensSettings.tsx', 'settings', 'Tokens de API', 'dialog', 'Concluir', [
      f('token', 'Token', 'preview', { value: 'kf_exemplo_****', hint: '«Copiar token»' }),
    ]),
    'api-token-revoke': confirm('Revogar token?', 'settings/ApiTokensSettings.tsx', 'settings', 'Tokens de API', 'Revogar', 'Os sistemas que usam este token deixam de ter acesso.', { danger: true }),
    'signing-server': form('Servidor que guarda as chaves', 'settings/SigningSettings.tsx', 'settings', 'Assinatura', 'dialog', 'Aplicado ao escolher', [
      f('server', 'Servidor', 'select', { options: SERVERS, value: SERVERS[1], hint: 'Sem confirmação; botão «Atualizar»' }),
    ]),
    'signing-root': form('Criar autoridade de assinatura', 'settings/SigningSettings.tsx', 'settings', 'Assinatura', 'dialog', 'Criar autoridade', [
      f('org', 'Organização', 'text', { req: true, value: 'Empresa Exemplo', hint: 'Máx. 64' }),
      f('root', 'Nome do certificado raiz (opcional)', 'text', { value: '', hint: 'Máx. 64' }),
      f('download', 'Depois de criada', 'info', { value: '«Descarregar raiz (.cer)»' }),
    ]),
    'signing-root-confirm': confirm('Criar a autoridade de assinatura?', 'settings/SigningSettings.tsx', 'settings', 'Assinatura', 'Criar autoridade', 'A raiz é criada uma única vez neste servidor e não pode ser substituída sem reinstalar a confiança em todos os computadores.'),
    'signing-product': form('Adicionar produto', 'settings/SigningSettings.tsx', 'settings', 'Assinatura', 'dialog', 'Adicionar produto', [
      f('name', 'Nome do produto', 'text', { req: true, value: 'App Exemplo' }),
      f('slug', 'Identificador', 'text', { req: true, value: 'app-exemplo', hint: 'Máx. 40' }),
    ]),
    'signing-key-new': confirm('Gerar nova chave para este produto?', 'settings/SigningSettings.tsx', 'settings', 'Assinatura', 'Gerar nova chave', 'As próximas assinaturas usam chave e certificado novos. Os binários já assinados continuam válidos.'),
    'signing-product-delete': confirm('Eliminar este produto de assinatura?', 'settings/SigningSettings.tsx', 'settings', 'Assinatura', 'Eliminar produto', 'A chave é apagada do servidor e os tokens que só assinam este produto são revogados.', { danger: true }),
    'signing-token-issued': form('Token de assinatura emitido', 'settings/SigningSettings.tsx', 'settings', 'Assinatura', 'dialog', 'Concluir', [
      f('token', 'Token', 'preview', { value: 'sign_exemplo_****', hint: '«Copiar token»' }),
      f('commands', 'Comandos', 'preview', { value: 'export SIGNING_URL=https://kaxafirme.example.com ...', hint: '«Copiar comandos»' }),
    ], { intro: 'Aberto por «Emitir token», sem opções nem confirmação.' }),
    'signing-token-revoke': confirm('Revogar este token de assinatura?', 'settings/SigningSettings.tsx', 'settings', 'Assinatura', 'Revogar', 'As compilações que usam este token deixam de conseguir assinar.', { danger: true }),
    'tagged-repo': form('Adicionar / Editar repositório multi-imagem', 'settings/TaggedRepositoriesSettings.tsx', 'settings', 'Imagens', 'dialog', 'Guardar repositório', [
      f('repository', 'Repositório', 'text', { req: true, value: 'empresa/private' }),
      f('rules', 'Regras', 'list', { columns: ['Padrão da tag', 'Tipo de imagem'], value: [['api-*', 'Aplicação']], hint: '«Adicionar regra»; hoje é formulário em linha' }),
    ], { edit: true }),
    'tagged-repo-delete': confirm('Deixar de distinguir as imagens por tag?', 'settings/TaggedRepositoriesSettings.tsx', 'settings', 'Imagens', 'Remover', 'Todas as tags voltam a partilhar a mesma classificação; as correções manuais por tag deixam de se aplicar.', {}, 'o nome do repositório'),
    'integration': form('Adicionar / Editar integração', 'settings/IntegrationDirectory.tsx', 'settings', 'Integrações', 'dialog', 'Guardar integração', [
      f('service', 'Serviço', 'select', { req: true, options: ['Bindnet', 'Portainer', 'Git', 'Docker Hub'], value: 'Git' }),
      f('name', 'Nome', 'text', { value: 'Git exemplo', when: ['service', ['Git', 'Docker Hub']] }),
      f('server', 'Servidor Docker', 'select', { options: SERVERS, value: SERVERS[0], when: ['service', ['Portainer', 'Bindnet']], hint: 'Bindnet só no local' }),
      f('url', 'URL', 'url', { value: 'https://git.example.com' }),
      f('user', 'Utilizador', 'text', { value: 'utilizador-exemplo', when: ['service', ['Git', 'Docker Hub', 'Portainer']] }),
      f('password', 'Senha', 'password', { value: '', when: ['service', 'Portainer'], hint: 'Obrigatória também ao editar' }),
      f('token', 'Token de acesso', 'password', { value: '', when: ['service', ['Git', 'Docker Hub', 'Bindnet']] }),
      f('ca', 'CA HTTPS (opcional)', 'textarea', { value: '', when: ['service', 'Bindnet'], adv: true }),
    ], { edit: true }),
    'integration-delete': confirm('Remover integração?', 'settings/IntegrationDirectory.tsx', 'settings', 'Integrações', 'Remover', 'Mostra apenas o nome da integração, sem dizer o que deixa de funcionar.', { danger: true }),
    'app-environment': form('Ambiente da instalação', 'settings/IntegrationDirectory.tsx', 'settings', 'Integrações', 'dialog', 'Guardar ambiente', [
      f('env', 'Ambiente da instalação', 'choice', { options: ['Produção', 'Teste', 'Desenvolvimento'], value: 'Produção' }),
    ]),
    'portainer-legacy': form('Portainer (componente sem entrada)', 'PortainerSettings.tsx', 'settings', 'Integrações', 'dialog', 'Guardar', [
      f('server', 'Servidor', 'select', { options: SERVERS, value: SERVERS[0] }),
      f('host', 'Host HTTPS', 'url', { value: 'https://portainer.example.com' }),
      f('user', 'Utilizador', 'text', { value: 'utilizador-exemplo' }),
      f('password', 'Senha', 'password', { value: '' }),
    ], { intro: 'Não é importado por nenhuma página; é a única entrada para «Adotar stacks do Portainer».' }),

    // ---------- Segurança ----------
    'sec-alert': form('Detalhe do alerta', 'security/SecurityAlerts.tsx, PortInsights.tsx', 'security', 'Segurança', 'page', 'Resolver', [
      f('facts', 'Dados', 'info', { value: 'Alvo, Origem, IP · País, Primeira e Última ocorrência, Ocorrências, Regra, Reconhecido/Resolvido/Notificado por, Detalhe técnico' }),
      f('http', 'Pedidos HTTP', 'preview', { value: 'Domínios, Rotas, Métodos, Códigos, User agents; Últimos pedidos expansíveis com cabeçalhos' }),
      f('ports', 'Portas e origens', 'preview', { value: 'Portas TCP, Zona da porta, Países de origem, IP / País / Tentativas' }),
      f('evidence', 'Evidência e Parâmetros (JSON)', 'preview', { value: '...' }),
      f('ai', 'Resoluções com IA', 'list', { columns: ['Estado', 'Agente', 'Veredicto', 'Diagnóstico'], value: [] }),
      f('note', 'Nota', 'textarea', { value: '', hint: 'Opcional, máx. 300. Botões «Reconhecer» e «Resolver»' }),
    ]),
    'sec-ai': form('Resolver com IA', 'security/SecurityAiDialog.tsx', 'security', 'Segurança', 'page', 'Enviar ao agente local', [
      f('alerts', 'Alertas selecionados', 'info', { value: 'Lista com severidade, regra, #id e alvo' }),
      f('engine', 'Agente', 'select', { options: ['Claude Code', 'Codex'], value: 'Claude Code' }),
      f('model', 'Modelo', 'select', { options: ['Opus', 'Sonnet', 'Haiku'], value: 'Sonnet', hint: 'Com Codex lista os modelos do executor' }),
      f('effort', 'Esforço de raciocínio', 'select', { options: ['Mínimo', 'Baixo', 'Médio', 'Alto', 'Muito alto', 'Máximo'], value: 'Alto', hint: '«Usar recomendação» conforme a severidade' }),
      f('runner', 'Agente local (máquina do KaxaFirme)', 'info', { value: 'Ligado/inacessível, CLIs disponíveis, comando de instalação quando falta' }),
      f('mode', 'Modo', 'choice', { options: ['Resolver imediatamente', 'Relatório e depois resolver'], value: 'Relatório e depois resolver' }),
      f('prompt', 'Descarregar prompt (.md)', 'preview', { value: 'alertas.md' }),
      f('recent', 'Execuções recentes', 'list', { columns: ['Estado', 'Agente', 'Alertas', 'Data'], value: [] }),
    ]),
    'sec-ai-runner': form('Configuração manual do executor de IA', 'security/SecurityAiDialog.tsx', 'security', 'Segurança', 'dialog', 'Guardar', [
      f('url', 'Endereço do executor', 'url', { req: true, value: 'http://runner.example.com:3170' }),
      f('token', 'Token', 'password', { value: '', hint: 'Só com permissão de definições; não aparece se vier de variáveis de ambiente' }),
    ]),
    'sec-ai-run': form('Execuções de IA / Resolução com IA', 'security/SecurityAiDialog.tsx', 'security', 'Segurança', 'page', 'Resolver', [
      f('status', 'Estado e cabeçalho', 'info', { value: 'Em execução, À espera de aprovação, A registar, Concluída, Falhou, Cancelada; agente, modelo, esforço, modo, alertas, aprovado por' }),
      f('output', 'Saída do agente', 'preview', { value: 'Registo em direto' }),
      f('report', 'Resumo, relatório e plano por alerta', 'preview', { value: 'Veredicto, diagnóstico, resolução, estado previsto/aplicado' }),
      f('actions', 'Ações propostas', 'list', { columns: ['Ação', 'Alvo', 'Duração', 'Motivo', 'Aplicar'], value: [['Bloquear IP', '192.0.2.7', '60 min', 'Varrimento', '']] }),
      f('history', 'Histórico de pedidos', 'list', { columns: ['Pedido', 'Estado', 'Quem', 'Observação', 'Relatório'], value: [] }),
      f('buttons', 'Botões', 'info', { value: '«Cancelar» / «Rejeitar relatório» (sem confirmação), «Pedir nova análise», «Resolver»' }),
    ]),
    'sec-ai-followup': form('Observação para nova análise ou resolução', 'security/SecurityAiDialog.tsx', 'security', 'Segurança', 'dialog', 'Enviar pedido de nova análise', [
      f('kind', 'Pedido', 'choice', { options: ['Pedir nova análise', 'Resolver'], value: 'Pedir nova análise' }),
      f('observation', 'Observação', 'textarea', { req: true, value: '', hint: 'Máx. 2000; opcional em «Resolver» (botão «Resolver agora»)' }),
    ]),
    'sec-ai-apply': confirm('Aplicar ação proposta pela IA', 'security/SecurityAiDialog.tsx', 'security', 'Segurança', 'Aplicar', 'Aplicar esta ação proposta pela IA no servidor? (janela nativa do navegador)'),
    'sec-reopen': confirm('Reabrir alerta', 'security/SecurityResolved.tsx', 'security', 'Segurança', 'Reabrir', 'Reabrir este alerta? Volta à lista de alertas ativos. (janela nativa do navegador)'),
    'sec-hold': form('Container retido', 'security/SecurityHolds.tsx', 'security', 'Segurança', 'dialog', 'Libertar', [
      f('info', 'Container, imagem, comando, padrão e data', 'info', { value: 'app-exemplo · comando suspeito' }),
      f('hours', 'Permitir este comando durante', 'select', { options: ['Sem exceção', ...DURATIONS], value: 'Sem exceção', hint: 'Alternativa: «Reiniciar container», sem confirmação' }),
    ]),
    'sec-block': form('Bloquear endereço', 'security/SecurityBlocks.tsx', 'security', 'Segurança', 'dialog', 'Bloquear', [
      f('ip', 'Endereço IP', 'text', { req: true, value: '192.0.2.7' }),
      f('minutes', 'Minutos', 'number', { value: 60, hint: '1 a 43200' }),
      f('reason', 'Motivo', 'text', { value: 'manual', hint: 'Máx. 200' }),
    ]),
    'sec-authorize': form('Autorizar endereço', 'security/SecurityBlocks.tsx', 'security', 'Segurança', 'dialog', 'Autorizar', [
      f('ip', 'Endereço', 'info', { value: '192.0.2.7: o bloqueio é levantado e passa a exceção temporária' }),
      f('hours', 'Duração', 'select', { options: DURATIONS, value: '24 horas' }),
      f('reason', 'Motivo', 'text', { value: '' }),
    ]),
    'sec-release': form('Libertar bloqueios de segurança', 'security/SecurityReleaseControl.tsx', 'security', 'Segurança', 'dialog', 'Libertar', [
      f('active', 'Libertação ativa', 'info', { value: 'Até quando, por quem e porquê; uma nova substitui a atual. Botão «Aplicar bloqueios agora»' }),
      f('scope', 'Âmbito', 'choice', { options: ['Todos os sites', 'Apenas os sites selecionados'], value: 'Todos os sites' }),
      f('sites', 'Sites', 'multi', { options: ['nginx/app.example.com.conf'], value: [], when: ['scope', 'Apenas os sites selecionados'], hint: '«Procurar site», «Todos», «Limpar seleção»' }),
      f('hours', 'Duração', 'select', { options: DURATIONS, value: '1 hora' }),
      f('reason', 'Motivo', 'text', { value: '', hint: 'Máx. 200' }),
    ]),
    'sec-exception': form('Criar exceção', 'security/SecurityExceptions.tsx', 'security', 'Segurança', 'dialog', 'Criar exceção', [
      f('ip', 'Endereço IP ou rede', 'text', { req: true, value: '192.0.2.0/24' }),
      f('hours', 'Duração', 'select', { options: DURATIONS, value: '24 horas' }),
      f('reason', 'Motivo', 'text', { value: '', hint: 'Máx. 200' }),
    ]),
    'sec-rules': form('Regras de segurança', 'security/SecurityRulesEditor.tsx', 'security', 'Segurança', 'page', 'Guardar regras', [
      { title: 'Modo e endereços', fields: [
        f('mode', 'Modo', 'choice', { options: ['Monitorizar', 'Proteger'], value: 'Monitorizar', hint: 'Ao passar a Proteger o botão é «Guardar e ativar proteção», sem confirmação' }),
        f('allowlist', 'Allowlist (IP ou CIDR)', 'textarea', { value: '192.0.2.10' }),
        f('denylist', 'Bloqueio permanente (IP ou CIDR)', 'textarea', { value: '', hint: 'Só no modo Proteger' }),
        f('autoResolve', 'Resolver alertas sem atividade (horas)', 'number', { value: 24, hint: '0 desativa' }),
        f('retention', 'Guardar alertas resolvidos (dias)', 'number', { value: 30 }),
      ] },
      { title: 'Deteção', fields: [
        f('httpOn', 'Tráfego HTTP (nginx)', 'switch', { value: true }),
        f('rpm', 'Pedidos por minuto por cliente', 'number', { value: 600 }),
        f('nf', 'Respostas 404 por minuto por cliente', 'number', { value: 60 }),
        f('auth', 'Respostas 401/403 por minuto por cliente', 'number', { value: 30 }),
        f('total', 'Pedidos por minuto no servidor', 'number', { value: 6000 }),
        f('exploit', 'Detetar padrões de exploração', 'switch', { value: true }),
        f('sshOn', 'SSH', 'switch', { value: true }),
        f('sshFails', 'Falhas por endereço na janela', 'number', { value: 10 }),
        f('sshWindow', 'Janela (minutos)', 'number', { value: 10 }),
        f('sshTotal', 'Falhas totais na janela', 'number', { value: 200 }),
        f('netOn', 'Ligações TCP', 'switch', { value: true }),
        f('synTotal', 'Ligações SYN_RECV no servidor', 'number', { value: 256 }),
        f('synIp', 'Ligações SYN_RECV por cliente', 'number', { value: 32 }),
        f('connIp', 'Ligações por cliente', 'number', { value: 100 }),
        f('netInterval', 'Intervalo TCP (segundos)', 'number', { value: 15 }),
        f('dockerOn', 'Docker', 'switch', { value: true }),
        f('trustedContainers', 'Containers de confiança', 'textarea', { value: '' }),
        f('trustedImages', 'Imagens de confiança', 'textarea', { value: '' }),
        f('restarts', 'Reinícios na janela', 'number', { value: 5 }),
        f('unknownImages', 'Alertar imagens desconhecidas', 'switch', { value: false }),
        f('holdExec', 'Reter (pausar) o container após um comando suspeito, até haver decisão', 'switch', { value: true }),
        f('trustHelpers', 'Confiar nos auxiliares do KaxaFirme', 'switch', { value: true }),
        f('integrityOn', 'Integridade', 'switch', { value: true }),
        f('integrityInterval', 'Intervalo da integridade (segundos)', 'number', { value: 300 }),
        f('logPaths', 'Caminhos de log permitidos', 'textarea', { value: '/var/log/nginx' }),
        f('resourcesOn', 'Recursos', 'switch', { value: true }),
        f('cpu', 'CPU (%)', 'number', { value: 90 }),
        f('memory', 'Memória (%)', 'number', { value: 90 }),
        f('disk', 'Disco (%)', 'number', { value: 90 }),
        f('sustain', 'Duração mínima (minutos)', 'number', { value: 5 }),
      ] },
      { title: 'Modo Proteger', fields: [
        f('blockMinutes', 'Duração do bloqueio (minutos)', 'number', { value: 60 }),
        f('rate', 'Pedidos por segundo por cliente', 'number', { value: 20 }),
        f('burst', 'Rajada permitida', 'number', { value: 40 }),
        f('conns', 'Ligações simultâneas por cliente', 'number', { value: 50 }),
        f('minSeverity', 'Severidade mínima para bloquear', 'choice', { options: ['Crítico', 'Alto', 'Médio'], value: 'Alto' }),
        f('blockRules', 'Alertas que bloqueiam o cliente', 'multi', { options: ['Inundação de pedidos HTTP', 'Varrimento de caminhos', 'Tentativa de exploração HTTP', 'Força bruta em autenticação HTTP', 'Inundação de ligações', 'SYN flood de um cliente'], value: ['Tentativa de exploração HTTP'] }),
        f('quarantine', 'Isolar configurações nginx maliciosas', 'switch', { value: false }),
        f('holdBlocks', 'Manter os bloqueios do agente até serem autorizados', 'switch', { value: true }),
        f('exploitPaths', 'Recusar no nginx os caminhos de exploração conhecidos (/.env, /.git/...)', 'switch', { value: true }),
        f('exceptionHours', 'Duração por omissão das exceções (horas)', 'number', { value: 24 }),
      ] },
      { title: 'Editor avançado (JSON)', fields: [
        f('json', 'Regras em JSON', 'code', { value: '{\n  "mode": "monitor"\n}', adv: true, hint: '«Recarregar», «Descartar alterações», revisão e autor' }),
      ] },
    ], { edit: true }),
    'sec-ssh-login': form('Login SSH retido', 'server-access/GateSteps.tsx (HeldLogins)', 'security', 'Sessões', 'dialog', 'Aprovar', [
      f('who', 'Utilizador, origem, hora e chave', 'info', { value: 'utilizador a partir de 192.0.2.20' }),
      f('code', 'Código', 'text', { value: '', hint: '8 dígitos; com o código completo o botão é «Validar código». Também «Recusar»' }),
    ]),
    'sec-ssh-end': confirm('Terminar a sessão SSH?', 'server-access/SshSessions.tsx', 'security', 'Sessões', 'Terminar sessão', 'A sessão é cortada de imediato e o que estiver a correr nela pode ser interrompido.', { danger: true }),
  });
})();
