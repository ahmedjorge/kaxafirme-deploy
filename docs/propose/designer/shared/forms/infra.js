// Proposta: formulários redesenhados da área infra.
(function () {
  const FORMS = (window.FORMS ||= {});
  const f = (id, label, type = 'text', extra = {}) => ({ id, label, type, ...extra });
  const adv = (id, label, type, extra = {}) => f(id, label, type, { adv: true, ...extra });
  const sec = (title, ...fields) => ({ title, fields });
  const typed = (text, extra = {}) => f('confirm', `Escreva ${text} para confirmar`, 'text', { req: true, match: text, ...extra });
  // Campos de hoje que deixam de se mostrar: drop('id-antigo', 'campo campo', 'porquê').
  const drop = (old, ids, why) => Object.fromEntries(ids.split(' ').map((id) => [`${old}.${id}`, why]));
  const inText = (...olds) => Object.assign({}, ...olds.map(([old, ids]) => drop(old, ids, 'passa para o texto da pergunta')));
  const once = (old, ids) => drop(old, ids, 'basta escrever o nome uma vez, nesta janela');
  function add(id, page, group, layout, title, submit, steps, extra = {}) {
    FORMS[id] = { title, page, group, layout, submit, danger: false, steps, ...extra };
  }
  function ask(id, page, group, title, submit, intro, extra = {}, fields = []) {
    add(id, page, group, 'confirm', title, submit, [{ fields }], { intro, ...extra });
  }

  /* ───────── Servidores ───────── */
  add('server', 'servers', 'Servidores', 'steps', 'Adicionar servidor', 'Guardar servidor', [
    sec('Como ligar',
      f('mode', 'Como quer ligar', 'choice', { options: ['Este computador', 'Um comando no servidor', 'Chave SSH'], value: 'Um comando no servidor', req: true, from: ['local'] })),
    sec('Servidor',
      f('name', 'Nome', 'text', { req: true, placeholder: 'srv-exemplo' }),
      f('host', 'Endereço ou IP', 'text', { req: true, placeholder: '192.0.2.10', from: ['pHost'], when: ['mode', ['Um comando no servidor', 'Chave SSH']] }),
      f('user', 'Utilizador SSH', 'text', { value: 'root', from: ['pUser'], when: ['mode', ['Um comando no servidor', 'Chave SSH']] }),
      f('key', 'Chave privada SSH', 'textarea', { placeholder: 'Cole a chave ou carregue o ficheiro', from: ['keyFile'], when: ['mode', 'Chave SSH'], hint: 'Ao editar, em branco mantém a chave atual.' }),
      f('pAuth', 'O SSH pede palavra-passe', 'switch', { value: false, when: ['mode', 'Um comando no servidor'] }),
      adv('port', 'Porta SSH', 'number', { value: 22, from: ['pPort'], when: ['mode', ['Um comando no servidor', 'Chave SSH']] }),
      adv('envs', 'Ambientes', 'multi', { options: ['Produção', 'Testes', 'Desenvolvimento'], value: ['Produção'] })),
    sec('Ligar',
      f('pCmd', 'Cole este comando no servidor', 'preview', { value: 'curl -fsSL https://kxf.example.com/pair/EXEMPLO | sh\n\nA aguardar a instalação. Expira às 14:30.', when: ['mode', 'Um comando no servidor'] }),
      f('test', 'Resultado do teste', 'preview', { value: 'SSH: ligado\nDocker: disponível', when: ['mode', ['Este computador', 'Chave SSH']] })),
  ], { edit: true, was: ['server', 'terminal'], gone: drop('terminal', 'state term', 'o terminal passa a ecrã próprio do servidor') });

  ask('server-delete', 'servers', 'Servidores', 'Remover o servidor srv-exemplo?', 'Remover servidor',
    'O servidor sai do KaxaFirme. Os containers e os dados que estão no servidor continuam a correr.',
    { danger: true, gone: inText(['server-delete', 'what affected confirm']) });

  add('minio-prepare', 'storage', 'Destinos', 'steps', 'Instalar MinIO', 'Instalar MinIO', [
    sec('Onde',
      f('target', 'Instalar em', 'choice', { options: ['Um servidor do KaxaFirme', 'Outra máquina, por comando'], value: 'Um servidor do KaxaFirme' }),
      f('server', 'Servidor', 'select', { req: true, options: ['srv-exemplo'], value: 'srv-exemplo', when: ['target', 'Um servidor do KaxaFirme'] }),
      f('serverType', 'Tipo de máquina', 'choice', { options: ['Ubuntu com sudo', 'Sem sudo (modo leve)'], value: 'Ubuntu com sudo', from: ['kind'], when: ['target', 'Outra máquina, por comando'] }),
      f('host', 'Domínio ou IP público', 'text', { req: true, placeholder: 's3.example.com', from: ['domain'], when: ['target', 'Outra máquina, por comando'] }),
      f('name', 'Nome do destino', 'text', { value: 'MinIO externo' }),
      f('https', 'Usar HTTPS no endereço público', 'switch', { value: true, when: ['target', 'Outra máquina, por comando'] }),
      adv('apiPort', 'Porta S3', 'number', { value: 3154 }),
      adv('consolePort', 'Porta da consola', 'number', { value: 3155 }),
      adv('bucket', 'Bucket', 'text', { value: 'kaxafirme' }),
      adv('accessKey', 'Chave de acesso', 'text', { from: ['access'], placeholder: 'gerada automaticamente' }),
      adv('secretKey', 'Chave secreta', 'password', { from: ['secret'], placeholder: 'gerada automaticamente' })),
    sec('Rever',
      f('command', 'O que vai acontecer', 'preview', { value: 'Container kaxafirme-minio em srv-exemplo\nPorta 3154 aberta; consola 3155 só no próprio servidor\nDestino registado: https://s3.example.com:3154', from: ['cmd', 'endpoint'] })),
  ], { was: ['minio-prepare', 'minio-install-quick', 'minio-install'], gone: drop('minio-install-quick', 'what affected', 'passa para o passo Rever') });

  ask('discovered-stack-remove', 'server-details', 'Stacks', 'Remover a stack loja do servidor?', 'Remover stack',
    'Os containers, redes e volumes da stack loja em srv-exemplo são apagados e os dados não se recuperam. As imagens ficam.',
    { danger: true, gone: inText(['discovered-stack-remove', 'what affected']) }, [typed('loja')]);
  ask('discovered-stack-adopt', 'server-details', 'Stacks', 'Passar a gerir a stack loja?', 'Gerir stack',
    'A stack loja fica gerida pelo KaxaFirme. Nada é parado nem alterado no servidor.',
    { gone: inText(['discovered-stack-adopt', 'what affected']) });

  ask('process-signal', 'server-details', 'Servidores', 'Terminar o processo node server.js?', 'Terminar processo',
    'O processo 4211 do utilizador deploy é encerrado em srv-exemplo.',
    { danger: true, gone: { ...inText(['process-signal', 'proc']), ...drop('process-signal', 'confirm', 'não há perda de dados guardados: basta o botão') } },
    [f('signal', 'Como terminar', 'choice', { options: ['Pedir que termine', 'Forçar paragem'], value: 'Pedir que termine' })]);

  /* ───────── Acesso ao servidor ───────── */
  ask('client-decide', 'server-details', 'Acesso ao servidor', 'Aceitar o KaxaFirme kxf-exemplo?', 'Aceitar KaxaFirme',
    'O KaxaFirme kxf-exemplo, do utilizador operador, passa a gerir este servidor.',
    { gone: inText(['client-decide', 'what affected']) });

  add('client-otp-code', 'server-details', 'Acesso ao servidor', 'dialog', 'Pedir acesso por email', 'Validar código', [
    { fields: [f('code', 'Código recebido por email', 'text', { req: true, placeholder: '8 dígitos', hint: 'Vale 10 minutos.' })] },
  ], { gone: drop('client-otp-code', 'req', 'o email é enviado ao abrir a janela') });

  add('otp-emails', 'server-details', 'Acesso ao servidor', 'page', 'Códigos por email', 'Guardar emails', [
    sec('Quem recebe',
      f('emails', 'Emails', 'tags', { placeholder: 'operacoes@example.com' })),
    sec('Servidor de email',
      f('copy', 'Usar o email do KaxaFirme', 'switch', { value: true }),
      f('host', 'Servidor SMTP', 'text', { placeholder: 'smtp.example.com', when: ['copy', false] }),
      f('from', 'Remetente', 'email', { placeholder: 'kxf@example.com', when: ['copy', false] }),
      f('user', 'Utilizador', 'text', { placeholder: 'kxf@example.com', when: ['copy', false] }),
      f('pass', 'Palavra-passe', 'password', { when: ['copy', false], hint: 'Em branco mantém a atual.' }),
      adv('port', 'Porta', 'number', { value: 587, when: ['copy', false] }),
      adv('security', 'Segurança', 'select', { options: ['STARTTLS', 'TLS', 'Sem cifra (só relay local)'], value: 'STARTTLS', when: ['copy', false] }),
      adv('clearPass', 'Apagar a palavra-passe guardada', 'switch', { value: false, when: ['copy', false] })),
  ], { edit: true });

  add('ssh-held-login', 'server-details', 'Acesso ao servidor', 'dialog', 'Aprovar o login de deploy?', 'Aprovar login', [
    { fields: [
      f('login', 'Pedido', 'info', { value: 'deploy de 192.0.2.44, hoje às 14:05', from: ['who'] }),
      f('code', 'Código de aprovação', 'text', { placeholder: '8 dígitos', hint: 'Só se recebeu um código.' }),
    ] },
  ], { was: ['ssh-held-login', 'sec-ssh-login'], gone: drop('ssh-held-login', 'decision', 'passa a dois botões: Aprovar e Recusar') });

  ask('ssh-session-kill', 'server-details', 'Acesso ao servidor', 'Terminar a sessão SSH de deploy?', 'Terminar sessão',
    'A sessão de deploy a partir de 192.0.2.44 é cortada de imediato e o que estiver a correr nela é interrompido.',
    { danger: true, was: ['ssh-session-kill', 'sec-ssh-end'], gone: inText(['ssh-session-kill', 'what affected'], ['sec-ssh-end', 'aviso']) });

  add('gate-whatsapp', 'server-details', 'Acesso ao servidor', 'page', 'Códigos por WhatsApp', 'Guardar WhatsApp', [
    sec('Ligação',
      f('copy', 'Usar o WhatsApp do KaxaFirme', 'switch', { value: true }),
      f('qr', 'Leia o QR com o telefone', 'preview', { value: '[QR]\nEstado: a aguardar leitura', from: ['state'], when: ['copy', false] }),
      f('jid', 'Grupo que recebe os códigos', 'text', { placeholder: '120363000000000000@g.us' }),
      adv('url', 'Endereço da Evolution API', 'url', { placeholder: 'https://evolution.example.com', when: ['copy', false] }),
      adv('instance', 'Instância', 'text', { placeholder: 'kxf-exemplo', when: ['copy', false] }),
      adv('apiKey', 'Chave da API', 'password', { when: ['copy', false], hint: 'Em branco mantém a atual.' }),
      adv('clearKey', 'Apagar a chave guardada', 'switch', { value: false, when: ['copy', false] })),
  ], { edit: true });

  ask('gate-master-key', 'server-details', 'Acesso ao servidor', 'Gerar uma nova chave mestra?', 'Gerar e descarregar chave',
    'A chave mestra de srv-exemplo é descarregada uma só vez. A chave anterior deixa de funcionar.',
    { danger: true, gone: inText(['gate-master-key', 'what affected']) });

  add('gate-activate', 'server-details', 'Acesso ao servidor', 'steps', 'Segundo fator no login SSH', 'Aplicar ao servidor', [
    sec('Acesso de recurso',
      f('state', 'Antes de ativar', 'info', { value: 'Precisa de dois fatores, um deles email ou WhatsApp. Estado atual: desligado.', from: ['need'] }),
      f('ok', 'Consigo entrar neste servidor pela consola do fornecedor', 'switch', { req: true, value: false }),
      f('note', 'Como lá chegar', 'text', { placeholder: 'Consola web do fornecedor' })),
    sec('Modo',
      f('mode', 'Modo', 'choice', { options: ['Em observação', 'Obrigatório', 'Desligado'], value: 'Em observação', hint: 'Em observação regista sem bloquear ninguém.' }),
      adv('fail', 'Se o verificador não responder', 'choice', { options: ['Deixar entrar (recomendado)', 'Recusar'], value: 'Deixar entrar (recomendado)' }),
      adv('wait', 'Esperar pela aprovação (segundos)', 'number', { value: 120 }),
      adv('emergency', 'Utilizadores que nunca esperam', 'tags', { value: ['root'] })),
    sec('Rever',
      f('recovery', 'Se ficar sem acesso, corra na consola', 'preview', { value: '# comando de recuperação\nSe não confirmar a ligação, tudo é reposto sozinho.' })),
  ], { was: ['gate-activate', 'gate-console'], gone: drop('gate-activate', 'sync', 'passa a botão ao lado do estado da chave') });

  add('ssh-key', 'server-details', 'Acesso ao servidor', 'dialog', 'Autorizar chave SSH', 'Guardar chave', [
    { fields: [
      f('name', 'Nome da chave', 'text', { req: true, placeholder: 'portátil-operações' }),
      f('user', 'Utilizador SSH', 'select', { req: true, options: ['root', 'deploy'], value: 'deploy' }),
      f('pub', 'Chave pública', 'textarea', { req: true, placeholder: 'ssh-ed25519 AAAA…', hint: 'Nunca cole a chave privada.' }),
    ] },
  ], { edit: true });
  ask('ssh-key-revoke', 'server-details', 'Acesso ao servidor', 'Revogar a chave portátil-operações?', 'Revogar chave',
    'Quem usa esta chave deixa de entrar como deploy em srv-exemplo.',
    { danger: true, gone: { ...inText(['ssh-key-revoke', 'what affected']), ...drop('ssh-key-revoke', 'confirm', 'a chave pode voltar a ser autorizada: basta o botão') } });

  /* ───────── Containers ───────── */
  ask('container-action', 'resources', 'Containers', 'Remover o container loja-web?', 'Remover container',
    'O container loja-web da stack loja em srv-exemplo é parado e removido. Os volumes e os dados ficam.',
    { danger: true, was: ['container-action', 'containers-action'], gone: { ...inText(['container-action', 'what affected'], ['containers-action', 'context list']), ...drop('container-action', 'confirm', 'não há perda de dados: basta o botão'), ...drop('containers-action', 'typed', 'não há perda de dados: basta o botão') } });
  ask('container-pull-recreate', 'resources', 'Containers', 'Recriar o container loja-web?', 'Recriar container',
    'O container é recriado a partir da stack loja, com uma breve interrupção. Os volumes ficam.',
    { was: ['container-pull-recreate', 'containers-pull-recreate'], gone: { ...inText(['container-pull-recreate', 'what affected'], ['containers-pull-recreate', 'context']), ...drop('container-pull-recreate', 'confirm', 'não há perda de dados: basta o botão'), ...drop('containers-pull-recreate', 'typed', 'não há perda de dados: basta o botão') } },
    [f('pull', 'Descarregar a imagem mais recente antes', 'switch', { value: true })]);

  add('container-networks', 'resources', 'Containers', 'dialog', 'Ligar a uma rede', 'Guardar ligação', [
    { fields: [
      f('container', 'Container', 'select', { req: true, options: ['loja-web'], value: 'loja-web' }),
      f('network', 'Rede', 'select', { req: true, options: ['wnet', 'backend'], value: 'backend' }),
      f('aliases', 'Nomes na rede', 'tags', { placeholder: 'web' }),
    ] },
  ], { edit: true, was: ['container-networks', 'network-connect'], gone: drop('container-networks', 'list', 'passa à lista de redes no detalhe do container') });
  ask('container-network-disconnect', 'resources', 'Containers', 'Desligar loja-web da rede backend?', 'Desligar da rede',
    'O container deixa de comunicar por esta rede e pelos nomes que tem nela.',
    { danger: true, was: ['container-network-disconnect', 'network-disconnect'], gone: { ...inText(['container-network-disconnect', 'what affected'], ['network-disconnect', 'context']), ...drop('container-network-disconnect', 'confirm', 'pode voltar a ligar: basta o botão'), ...drop('network-disconnect', 'typed', 'pode voltar a ligar: basta o botão') } });

  add('port-publish', 'resources', 'Containers', 'dialog', 'Publicar porta', 'Publicar porta', [
    { fields: [
      f('cport', 'Porta no container', 'select', { options: ['80/TCP'], value: '80/TCP', from: ['inside'] }),
      f('hport', 'Porta de acesso', 'number', { req: true, placeholder: '8081', from: ['hostPort'] }),
      f('life', 'Duração', 'choice', { options: ['Temporária', 'Enquanto for usada', 'Permanente'], value: 'Temporária', from: ['duration'] }),
      f('minutes', 'Disponível durante (minutos)', 'number', { value: 60, when: ['life', 'Temporária'] }),
      f('idle', 'Fechar após (minutos sem uso)', 'number', { value: 15, when: ['life', 'Enquanto for usada'] }),
      adv('how', 'Como publicar', 'choice', { options: ['Encaminhamento (sem interrupção)', 'Direto (recria o serviço)'], value: 'Encaminhamento (sem interrupção)', from: ['method'] }),
      adv('where', 'Onde abrir a porta', 'choice', { options: ['No KaxaFirme, por túnel SSH', 'No servidor da stack'], value: 'No KaxaFirme, por túnel SSH', from: ['mode'] }),
    ] },
  ], { gone: drop('port-publish', 'active', 'passa à lista de portas publicadas no detalhe do container') });

  add('image-create', 'resources', 'Imagens', 'dialog', 'Criar imagem de loja-web', 'Criar imagem', [
    { fields: [
      f('registry', 'Registry', 'select', { req: true, options: ['conta-exemplo (Docker Hub)'], value: 'conta-exemplo (Docker Hub)' }),
      f('repo', 'Repositório', 'text', { req: true, placeholder: 'exemplo/loja-web', from: ['repository'] }),
      f('tag', 'Tag', 'text', { value: 'snapshot' }),
      f('publish', 'Publicar no registry depois de criar', 'switch', { value: false }),
      f('removeLocal', 'Remover a imagem do servidor depois de publicar', 'switch', { value: false, from: ['removeAfter'], when: ['publish', true] }),
      adv('volumes', 'Incluir dados destes volumes', 'multi', { options: ['loja_uploads'], value: [], hint: 'Quem usar a imagem fica com acesso a estes dados.' }),
    ] },
  ], { gone: { ...drop('image-create', 'ref preview', 'a referência aparece por baixo do repositório') } });
  add('image-publish', 'resources', 'Imagens', 'dialog', 'Publicar imagem', 'Publicar imagem', [
    { fields: [
      f('registry', 'Registry', 'select', { req: true, options: ['conta-exemplo (Docker Hub)'], value: 'conta-exemplo (Docker Hub)' }),
      f('removeLocal', 'Remover a imagem do servidor depois de publicar', 'switch', { value: false }),
    ] },
  ]);

  add('database-download', 'resource-details', 'Containers', 'page', 'Descarregar dados', 'Descarregar', [
    sec('O que descarregar',
      f('tab', 'Formato', 'choice', { options: ['Cópia completa (dump)', 'Dados CSV ou JSON'], value: 'Cópia completa (dump)' }),
      f('scope', 'Âmbito', 'select', { options: ['Todas as bases de dados', 'Escolher bases de dados', 'Escolher objetos'], value: 'Escolher bases de dados', when: ['tab', 'Cópia completa (dump)'] }),
      f('databases', 'Bases de dados', 'multi', { options: ['loja', 'relatorios'], value: ['loja'], from: ['db', 'dbs', 'database', 'dumpDatabase'], when: ['scope', 'Escolher bases de dados'] }),
      f('objects', 'Esquemas, tabelas e utilizadores', 'picker', { options: ['loja.public.clientes', 'loja.public.pedidos', 'utilizador app', 'grupo leitura'], from: ['pgObjects', 'pgUsers', 'tables'], when: ['scope', 'Escolher objetos'] }),
      f('dataDb', 'Base de dados', 'select', { options: ['loja'], value: 'loja', from: ['dataDatabase'], when: ['tab', 'Dados CSV ou JSON'] }),
      f('table', 'Tabela ou coleção', 'picker', { options: ['clientes · 12 MB', 'pedidos · 40 MB'], from: ['dataTable'], when: ['tab', 'Dados CSV ou JSON'] }),
      f('format', 'Tipo de ficheiro', 'choice', { options: ['CSV', 'JSON'], value: 'CSV', from: ['dataFormat'], when: ['tab', 'Dados CSV ou JSON'] }),
      adv('limit', 'Limite de linhas', 'number', { placeholder: 'todas', when: ['tab', 'Dados CSV ou JSON'] })),
    sec('Opções',
      adv('content', 'Conteúdo', 'choice', { options: ['Estrutura e dados', 'Só dados', 'Só estrutura'], value: 'Estrutura e dados', from: ['dumpOptions', 'pgDataOnly'], when: ['tab', 'Cópia completa (dump)'] }),
      adv('users', 'Incluir utilizadores e permissões', 'switch', { value: false, when: ['tab', 'Cópia completa (dump)'] }),
      adv('gzip', 'Comprimir (gzip)', 'switch', { value: true, from: ['compress'], when: ['tab', 'Cópia completa (dump)'] }),
      adv('custom', 'Formato próprio do PostgreSQL (pg_restore)', 'switch', { value: false, when: ['scope', 'Escolher bases de dados'] }),
      adv('clean', 'Apagar os objetos antes de os recriar', 'switch', { value: false, when: ['tab', 'Cópia completa (dump)'] }),
      adv('flags', 'Opções extra do comando', 'text', { from: ['pgFlags'], placeholder: '--no-owner', when: ['tab', 'Cópia completa (dump)'] })),
  ], { was: ['database-download', 'db-download'] });

  add('database-recovery', 'resource-details', 'Containers', 'dialog', 'Verificar e recuperar base', 'Executar operação', [
    { fields: [
      f('op', 'Operação', 'select', { req: true, options: ['Verificar com pg_amcheck', 'Reconstruir índices', 'Reparar base MongoDB', 'Verificar AOF', 'Reparar AOF', 'Verificar RDB'], value: 'Verificar com pg_amcheck', from: ['operation'] }),
      f('desc', 'O que acontece', 'info', { value: 'Verifica tabelas e índices com a base a correr. Não altera dados.', from: ['aviso'] }),
      f('confirm', 'Escreva loja-db para confirmar', 'text', { req: true, match: 'loja-db', from: ['confirmName'], when: ['op', ['Reconstruir índices', 'Reparar base MongoDB', 'Reparar AOF']] }),
    ] },
  ], { was: ['database-recovery', 'db-recovery'] });

  /* ───────── Restaurar ───────── */
  add('container-restore', 'resources', 'Cópias', 'steps', 'Restaurar loja-db', 'Restaurar base de dados', [
    sec('De onde',
      f('mode', 'Restaurar a partir de', 'choice', { options: ['Uma cópia', 'Outro container', 'Um ficheiro'], value: 'Uma cópia' }),
      f('backup', 'Cópia', 'picker', { options: ['Deste container · loja-diario, hoje 03:00', 'Compatível · loja-testes, ontem 03:00'], from: ['tab'], when: ['mode', 'Uma cópia'] }),
      f('source', 'Container de origem', 'picker', { options: ['loja-db-testes · srv-exemplo'], from: ['liveSource'], when: ['mode', 'Outro container'] }),
      f('file', 'Ficheiro', 'file', { when: ['mode', 'Um ficheiro'], hint: 'SQL, dump, arquivo, TAR, CSV ou JSON.' }),
      adv('command', 'Comando de restauro próprio', 'code', { placeholder: 'psql -U postgres -f backup.sql', when: ['mode', 'Uma cópia'] })),
    sec('O que restaurar',
      f('scope', 'O quê', 'choice', { options: ['Tudo', 'Escolher'], value: 'Tudo', from: ['liveWhat'], when: ['mode', 'Outro container'] }),
      f('pgObjects', 'Bases, esquemas, tabelas e utilizadores', 'picker', { options: ['loja', 'loja.public.clientes', 'utilizador app'], from: ['srcDb', 'tables'], when: ['scope', 'Escolher'] }),
      f('content', 'Conteúdo', 'choice', { options: ['Estrutura e dados', 'Só dados', 'Só estrutura'], value: 'Estrutura e dados', when: ['mode', 'Outro container'] }),
      f('mapping', 'Nomes no destino', 'list', { columns: ['Origem', 'Nome no destino', 'Esquema'], value: [['loja', 'loja', 'public']], when: ['mode', 'Outro container'] }),
      f('fmt', 'Formato do ficheiro', 'select', { options: ['Dump SQL', 'PostgreSQL (pg_restore)', 'Arquivo MongoDB', 'TAR com utilizadores', 'CSV', 'JSON'], value: 'Dump SQL', from: ['fileTarget'], when: ['mode', 'Um ficheiro'] }),
      f('targetDb', 'Base de dados de destino', 'text', { value: 'loja', when: ['mode', 'Um ficheiro'] }),
      f('targetSchema', 'Esquema de destino', 'text', { value: 'public', when: ['fmt', ['CSV', 'JSON']] }),
      f('targetTable', 'Tabela ou coleção de destino', 'text', { placeholder: 'clientes', when: ['fmt', ['CSV', 'JSON']] }),
      adv('gz', 'Ficheiro comprimido (gzip)', 'switch', { value: false, when: ['mode', 'Um ficheiro'] }),
      adv('restoreUsers', 'Restaurar utilizadores e permissões', 'switch', { value: false, when: ['mode', 'Um ficheiro'] }),
      adv('drop', 'Apagar os objetos existentes antes', 'switch', { value: false, when: ['mode', 'Um ficheiro'] }),
      adv('dbOpts', 'Opções do comando', 'multi', { from: ['pgOpts', 'myOpts', 'mongoOpts'], options: ['Apagar antes de criar', 'Ignorar o dono dos objetos', 'Ignorar permissões', 'Sem comentários', 'Sem tablespaces', 'Dados como INSERT', 'Aspas em todos os nomes', 'Desativar triggers', 'Parar no primeiro erro'], value: ['Apagar antes de criar', 'Ignorar o dono dos objetos', 'Ignorar permissões'], when: ['mode', 'Outro container'] }),
      adv('flags', 'Opções extra do comando', 'text', { placeholder: '--no-owner', when: ['mode', 'Outro container'] })),
    sec('Rever',
      f('preview', 'O que vai acontecer', 'preview', { value: 'Os dados da base loja em loja-db (srv-exemplo) são substituídos e não se recuperam.\nOrigem: loja-diario, hoje 03:00', from: ['warn', 'summary', 'text'] }),
      typed('loja-db', { from: ['typed'] })),
  ], { danger: true, was: ['container-restore', 'container-restore-confirm'], gone: {
    ...drop('container-restore', 'progress', 'o progresso passa ao painel de operações'),
    ...drop('container-restore-confirm', 'context', 'passa para o passo Rever'), ...once('container-restore-confirm', 'typed2') } });

  add('volume-restore', 'resources', 'Cópias', 'steps', 'Restaurar o volume loja_uploads', 'Restaurar volume', [
    sec('De onde',
      f('source', 'Restaurar a partir de', 'choice', { options: ['Cópia deste volume', 'Outra cópia', 'Outro volume', 'Link', 'Ficheiro'], value: 'Cópia deste volume' }),
      f('backup', 'Cópia', 'picker', { options: ['uploads, hoje 03:00'], when: ['source', ['Cópia deste volume', 'Outra cópia']] }),
      f('volume', 'Volume de origem', 'picker', { options: ['loja_uploads_antigo · srv-exemplo'], when: ['source', 'Outro volume'] }),
      f('url', 'Link do ficheiro', 'url', { placeholder: 'https://files.example.com/volume.tar.gz', when: ['source', 'Link'] }),
      f('file', 'Ficheiro', 'file', { when: ['source', 'Ficheiro'], hint: 'TAR ou TAR.GZ.' })),
    sec('Rever',
      f('preventive', 'Fazer uma cópia do volume antes', 'switch', { value: true }),
      f('preview', 'O que vai acontecer', 'preview', { value: 'Os containers que usam loja_uploads são parados.\nO conteúdo atual é substituído.', from: ['warn', 'two'] }),
      typed('loja_uploads', { from: ['typed'] })),
  ], { danger: true, was: ['volume-restore', 'volume-restore-confirm'], gone: { ...drop('volume-restore', 'progress', 'o progresso passa ao painel de operações'), ...once('volume-restore-confirm', 'typed2') } });

  /* ───────── Volumes, redes, imagens ───────── */
  add('volume', 'resources', 'Volumes e redes', 'dialog', 'Novo volume', 'Criar volume', [
    { fields: [
      f('server', 'Servidor', 'select', { req: true, options: ['srv-exemplo'], value: 'srv-exemplo' }),
      f('name', 'Nome', 'text', { req: true, placeholder: 'loja_uploads' }),
      adv('driver', 'Driver', 'text', { value: 'local' }),
      adv('labels', 'Etiquetas', 'env'),
      adv('options', 'Opções do driver', 'env'),
    ] },
  ], { edit: true, gone: drop('volume', 'force', 'passa para a confirmação de recriar o volume') });
  add('network', 'resources', 'Volumes e redes', 'dialog', 'Nova rede', 'Criar rede', [
    { fields: [
      f('server', 'Servidor', 'select', { req: true, options: ['srv-exemplo'], value: 'srv-exemplo' }),
      f('name', 'Nome', 'text', { req: true, placeholder: 'backend' }),
      f('internal', 'Sem acesso à internet', 'switch', { value: false }),
      adv('driver', 'Driver', 'text', { value: 'bridge' }),
      adv('subnet', 'Sub-rede', 'text', { placeholder: '172.30.0.0/16' }),
      adv('ipRange', 'Gama de IPs', 'text', { placeholder: '172.30.5.0/24' }),
      adv('gateway', 'Gateway', 'text', { placeholder: '172.30.0.1' }),
      adv('attachable', 'Aceitar containers avulsos', 'switch', { value: false }),
      adv('ipv6', 'IPv6', 'switch', { value: false }),
      adv('labels', 'Etiquetas', 'env'),
      adv('options', 'Opções do driver', 'env'),
    ] },
  ], { edit: true, gone: drop('network', 'force', 'passa para a confirmação de recriar a rede') });
  ask('volume-recreate', 'resources', 'Volumes e redes', 'Recriar o volume loja_uploads?', 'Recriar volume',
    'O volume é apagado e criado de novo, vazio. Os dados não se recuperam.',
    { danger: true, gone: inText(['volume-recreate', 'what affected']) },
    [typed('loja_uploads'), adv('force', 'Forçar mesmo com o volume em uso', 'switch', { value: false })]);
  ask('network-recreate', 'resources', 'Volumes e redes', 'Recriar a rede backend?', 'Recriar rede',
    'Os containers ligados a backend ficam sem ela até serem ligados de novo.',
    { danger: true }, [adv('force', 'Forçar mesmo com a rede em uso', 'switch', { value: false })]);
  ask('volume-remove', 'resources', 'Volumes e redes', 'Remover o volume loja_uploads?', 'Remover volume',
    'O volume de srv-exemplo e todos os seus dados são apagados e não se recuperam.',
    { danger: true, gone: inText(['volume-remove', 'what affected']) }, [typed('loja_uploads')]);
  ask('volume-clear', 'resources', 'Volumes e redes', 'Limpar os dados do volume loja_uploads?', 'Limpar volume',
    'Todo o conteúdo é apagado e não se recupera. Os containers que o usam podem ficar com dados corrompidos.',
    { danger: true, gone: { ...inText(['volume-clear', 'what affected context w']), ...drop('volume-clear', 'wait wait2', 'não há contagens'), ...once('volume-clear', 'typed2 typed3') } },
    [typed('loja_uploads', { from: ['typed'] })]);
  ask('volume-file-delete', 'resources', 'Volumes e redes', 'Eliminar o ficheiro relatorio.csv?', 'Eliminar ficheiro',
    'O ficheiro é apagado do volume loja_uploads e não se recupera.',
    { danger: true, gone: inText(['volume-file-delete', 'what affected']) }, [typed('relatorio.csv')]);
  ask('network-remove', 'resources', 'Volumes e redes', 'Remover a rede backend?', 'Remover rede',
    'A rede não está a ser usada e é removida de srv-exemplo.',
    { gone: { ...inText(['network-remove', 'what affected']), ...drop('network-remove', 'confirm', 'rede sem uso e sem dados: basta o botão') } });
  ask('image-remove', 'resources', 'Imagens', 'Remover a imagem loja-web:1.4?', 'Remover imagem',
    'A imagem sai de srv-exemplo. Se não estiver num registry, terá de ser criada de novo.',
    { danger: true, gone: { ...inText(['image-remove', 'what affected']), ...drop('image-remove', 'confirm', 'nenhum dado é perdido: basta o botão') } });

  add('classify', 'resources', 'Containers', 'dialog', 'Que tipo é este?', 'Aplicar tipo', [
    { fields: [
      f('kind', 'Tipo', 'picker', { options: ['PostgreSQL', 'MySQL', 'MariaDB', 'MongoDB', 'Redis', 'MinIO (S3)', 'RabbitMQ', 'ERP interno', 'Sem tipo', 'Reconhecer automaticamente'], value: 'PostgreSQL', from: ['search'] }),
    ] },
  ], { edit: true, gone: drop('classify', 'current', 'o tipo atual vem já escolhido na lista') });
  add('classify-kind', 'resources', 'Containers', 'dialog', 'Novo tipo', 'Guardar tipo', [
    { fields: [
      f('name', 'Nome', 'text', { req: true, placeholder: 'Loja API' }),
      f('logo', 'Logótipo', 'file', { hint: 'Imagem PNG, JPEG, WebP, GIF ou SVG.' }),
    ] },
  ], { edit: true });
  ask('classify-kind-delete', 'resources', 'Containers', 'Eliminar o tipo Loja API?', 'Eliminar tipo',
    'Os containers, volumes e imagens com este tipo voltam ao reconhecimento automático, em todos os servidores.',
    { gone: { ...inText(['classify-kind-delete', 'what']), ...drop('classify-kind-delete', 'confirm typed', 'nenhum dado é perdido: basta o botão') } });

  /* ───────── Domínios ───────── */
  add('site-new', 'domains', 'Domínios', 'steps', 'Publicar domínio', 'Publicar domínio', [
    sec('O que publicar',
      f('source', 'Publicar', 'choice', { options: ['Um container', 'Uma stack (publish.template)', 'Uma stack, automático', 'Outro destino'], value: 'Um container', from: ['mode', 'src'] }),
      f('container', 'Container', 'picker', { options: ['loja / loja-web'], from: ['service'], when: ['source', 'Um container'] }),
      f('port', 'Porta', 'select', { options: ['80', '3000'], value: '80', when: ['source', 'Um container'] }),
      f('stack', 'Stack', 'picker', { options: ['loja'], when: ['source', ['Uma stack (publish.template)', 'Uma stack, automático']] }),
      f('upstream', 'Destino (container:porta ou endereço)', 'text', { placeholder: 'web.loja.wnet:8080', when: ['source', 'Outro destino'] }),
      adv('alias', 'Nome do container na rede', 'select', { options: ['loja-web'], value: 'loja-web', when: ['source', 'Um container'] }),
      adv('dynamic', 'O nginx continua a arrancar se o destino estiver parado', 'switch', { value: true, when: ['source', 'Outro destino'] })),
    sec('Domínios',
      f('domains', 'Domínios', 'tags', { placeholder: 'loja.example.com', when: ['source', ['Um container', 'Outro destino']] }),
      f('pubs', 'Serviços a publicar', 'list', { columns: ['Publicar', 'Serviço', 'Domínios', 'Destino'], value: [['sim', 'web', 'loja.example.com', 'loja-web:80']], from: ['publications', 'items', 'services'], when: ['source', 'Uma stack (publish.template)'] }),
      f('base', 'Domínio base', 'text', { placeholder: 'loja.example.com', when: ['source', 'Uma stack, automático'] }),
      f('wildcard', 'Um só certificado para todos os subdomínios', 'switch', { value: true, when: ['source', 'Uma stack, automático'] }),
      f('check', 'Verificação dos domínios', 'preview', { value: 'loja.example.com: aponta para este servidor e está livre' }),
      f('replace', 'Substituir o que já usa estes domínios', 'switch', { value: false, from: ['replaceUse'], hint: 'O site atual é desativado e guardado.' }),
      adv('name', 'Nome da configuração', 'text', { from: ['file'], placeholder: 'igual ao primeiro domínio' }),
      adv('health', 'Caminho de verificação', 'text', { placeholder: '/api/health', when: ['source', 'Um container'] })),
    sec('Segurança',
      f('ssl', 'Certificado', 'choice', { options: ['Let’s Encrypt', 'Autoassinado', 'Bindnet', 'Já existente', 'Sem HTTPS'], value: 'Let’s Encrypt' }),
      f('cert', 'Certificado existente', 'select', { options: ['app.example.com'], when: ['ssl', 'Já existente'] }),
      f('force', 'Redirecionar HTTP para HTTPS', 'switch', { value: true, from: ['redirect', 'forceHttps'] }),
      f('zones', 'Quem pode aceder', 'choice', { options: ['Países por omissão do servidor', 'Todos os países', 'Escolher países'], value: 'Países por omissão do servidor', from: ['zoneMode'] }),
      f('countries', 'Países', 'multi', { options: ['ST', 'PT', 'AO', 'CV'], value: ['ST'], when: ['zones', 'Escolher países'] }),
      adv('upload', 'Tamanho máximo de envio (MB)', 'number', { value: 100, from: ['body', 'maxBody'] }),
      adv('ws', 'WebSocket', 'switch', { value: true, from: ['websocket'] }),
      adv('ipv6', 'IPv6', 'switch', { value: false }),
      adv('tConnect', 'Tempo para ligar (segundos)', 'number', { value: 10, from: ['connect'] }),
      adv('tRead', 'Tempo de leitura (segundos)', 'number', { value: 3600, from: ['read'] }),
      adv('tSend', 'Tempo de envio (segundos)', 'number', { value: 3600, from: ['send'] }),
      adv('directives', 'Diretivas extra do nginx', 'list', { columns: ['Diretiva'] })),
    sec('Rever',
      f('preview', 'Configuração que será criada', 'preview', { value: 'server {\n  server_name loja.example.com;\n  location / { proxy_pass http://loja-web:80; }\n}', from: ['nginx', 'conf'] })),
  ], { edit: true, was: ['site-new', 'container-domains', 'site-service', 'site-template', 'site-auto', 'domain-publish', 'domain-publish-template', 'domain-publish-auto', 'domain-replace'],
    gone: drop('domain-replace', 'context', 'os sites a substituir aparecem na verificação dos domínios') });

  ask('publication-remove', 'domains', 'Domínios', 'Remover a publicação de loja.example.com?', 'Remover publicação',
    'O site deixa de responder neste domínio. O certificado fica guardado.',
    { danger: true, was: ['publication-remove', 'domain-remove'], gone: { ...inText(['publication-remove', 'what affected'], ['domain-remove', 'context']), ...drop('publication-remove', 'confirm', 'pode publicar de novo: basta o botão'), ...drop('domain-remove', 'typed', 'pode publicar de novo: basta o botão') } });
  ask('local-site-toggle', 'domains', 'Domínios', 'Desativar o site loja.local.example.com?', 'Desativar site',
    'O site deixa de responder até voltar a ser ativado.',
    { danger: true, gone: inText(['local-site-toggle', 'what affected']) });

  /* ───────── nginx ───────── */
  add('nginx-file', 'domains', 'nginx', 'page', 'Novo ficheiro de configuração', 'Guardar e testar', [
    sec('Ficheiro',
      f('name', 'Nome do ficheiro', 'text', { req: true, placeholder: 'app.example.com', from: ['path'] }),
      f('tab', 'Editor', 'choice', { options: ['Visual', 'Texto'], value: 'Visual' })),
    sec('Site',
      f('serverName', 'Domínios', 'tags', { placeholder: 'app.example.com', when: ['tab', 'Visual'] }),
      f('cert', 'Certificado', 'select', { options: ['Sem certificado', 'app.example.com'], value: 'app.example.com', when: ['tab', 'Visual'] }),
      f('redirect', 'Redirecionar para HTTPS', 'switch', { value: true, when: ['tab', 'Visual'] }),
      f('locations', 'Caminhos', 'list', { columns: ['Caminho', 'Destino', 'WebSocket', 'Cabeçalhos de proxy', 'Outras diretivas'], value: [['/', 'http://app:8080', 'sim', 'sim', '']], when: ['tab', 'Visual'] }),
      adv('listen', 'Portas', 'list', { columns: ['Porta e opções'], value: [['443 ssl']], when: ['tab', 'Visual'] }),
      adv('body', 'Tamanho máximo de envio', 'text', { value: '20m', when: ['tab', 'Visual'] }),
      adv('acme', 'Responder ao Let’s Encrypt', 'switch', { value: true, when: ['tab', 'Visual'] }),
      adv('headers', 'Cabeçalhos de resposta', 'list', { columns: ['Cabeçalho e valor'], when: ['tab', 'Visual'] }),
      adv('directives', 'Outras diretivas', 'env', { when: ['tab', 'Visual'] })),
    sec('Conteúdo',
      f('text', 'Configuração', 'code', { value: 'server {\n  listen 80;\n  server_name app.example.com;\n}', when: ['tab', 'Texto'] })),
  ], { edit: true, was: ['nginx-file', 'nginx-tree-file'] });
  ask('nginx-file-delete', 'domains', 'nginx', 'Apagar o ficheiro app.example.com?', 'Apagar ficheiro',
    'O site deixa de responder. Fica uma cópia no histórico e, se o nginx falhar o teste, o ficheiro é reposto.',
    { danger: true, was: ['nginx-file-delete', 'nginx-entry-delete'], gone: { ...inText(['nginx-file-delete', 'what affected'], ['nginx-entry-delete', 'what affected']), ...drop('nginx-file-delete', 'confirm', 'há cópia no histórico: basta o botão'), ...drop('nginx-entry-delete', 'confirm', 'há cópia no histórico: basta o botão') } });
  add('nginx-folder', 'domains', 'nginx', 'dialog', 'Nova pasta', 'Criar pasta', [
    { fields: [f('name', 'Nome', 'text', { req: true, placeholder: 'custom' })] },
  ]);
  ask('nginx-setup', 'domains', 'nginx', 'Instalar o nginx neste servidor?', 'Instalar nginx',
    'O nginx do KaxaFirme passa a usar as portas 80 e 443. Se já houver um, é parado por instantes e fica guardado para voltar atrás.',
    { danger: true, gone: { ...inText(['nginx-setup', 'what affected']), ...drop('nginx-setup', 'confirm', 'nenhum dado é perdido: basta o botão') } });
  add('nginx-repair', 'domains', 'nginx', 'dialog', 'Corrigir problemas do nginx', 'Aplicar correções', [
    { fields: [
      f('plan', 'O que foi encontrado', 'preview', { value: 'A corrigir: 2 sites param o nginx se o container parar\nPor resolver à mão: certificado de app.example.com a expirar' }),
      f('auto', 'Corrigir automaticamente daqui em diante', 'switch', { value: false }),
    ] },
  ]);

  /* ───────── Certificados ───────── */
  add('certificate-issue', 'domains', 'Certificados', 'dialog', 'Emitir certificado', 'Emitir certificado', [
    { fields: [
      f('domains', 'Domínios', 'tags', { req: true, placeholder: 'app.example.com' }),
      f('kind', 'Tipo', 'choice', { options: ["Let's Encrypt", 'Autoassinado'], value: "Let's Encrypt" }),
      f('days', 'Válido por (dias)', 'number', { value: 365, when: ['kind', 'Autoassinado'] }),
      f('auto', 'Renovar automaticamente', 'switch', { value: true }),
      adv('key', 'Chave', 'select', { options: ['ECDSA P256', 'ECDSA P384', 'RSA 2048', 'RSA 3072', 'RSA 4096'], value: 'ECDSA P256' }),
    ] },
  ]);
  add('certificate-settings', 'domains', 'Certificados', 'dialog', 'Definições dos certificados', 'Guardar definições', [
    { fields: [
      f('email', 'Email para avisos de expiração', 'email', { placeholder: 'ops@example.com' }),
      f('before', 'Renovar quando faltarem (dias)', 'number', { value: 30 }),
      f('ips', 'IPs públicos deste servidor', 'tags', { placeholder: '192.0.2.10' }),
      adv('dir', 'Autoridade', 'select', { options: ["Let's Encrypt", "Let's Encrypt (testes)", 'Outra'], value: "Let's Encrypt" }),
      adv('url', 'Endereço da autoridade', 'url', { placeholder: 'https://acme.example.com/directory', when: ['dir', 'Outra'] }),
      adv('ca', 'Certificado da autoridade (PEM)', 'textarea', { when: ['dir', 'Outra'] }),
    ] },
  ], { edit: true, gone: drop('certificate-settings', 'last', 'passa à lista de certificados') });
  ask('certificate-delete', 'domains', 'Certificados', 'Apagar o certificado app.example.com?', 'Apagar certificado',
    'O certificado e a chave são apagados do servidor e não se recuperam.',
    { danger: true, gone: inText(['certificate-delete', 'what']) }, [typed('app.example.com')]);
  ask('certificate-key-download', 'domains', 'Certificados', 'Descarregar a chave privada?', 'Descarregar chave',
    'Quem tiver a chave pode fazer-se passar pelo domínio. Guarde-a em segurança; o descarregamento fica registado.',
    { gone: inText(['certificate-key-download', 'what']) });

  /* ───────── Zonas e firewall ───────── */
  add('site-zones', 'domains', 'Zonas e firewall', 'dialog', 'Quem pode aceder ao site', 'Aplicar países', [
    { fields: [
      f('countries', 'Países permitidos', 'multi', { options: ['ST', 'PT', 'AO'], value: ['ST'], hint: 'Vazio deixa entrar todos.' }),
      f('region', 'Juntar um grupo', 'select', { options: ['CPLP', 'PALOP', 'UE', 'Clientes Europa'], from: ['quick'] }),
    ] },
  ], { edit: true });
  add('zones', 'domains', 'Zonas e firewall', 'dialog', 'Países permitidos em vários sites', 'Aplicar países', [
    { fields: [
      f('sites', 'Sites', 'multi', { options: ['Novos sites', 'app.example.com', 'loja.example.com'], value: ['Novos sites'] }),
      f('countries', 'Países permitidos', 'multi', { options: ['ST', 'PT', 'AO'], value: ['ST'], hint: 'Vazio deixa entrar todos.' }),
      f('region', 'Juntar um grupo', 'select', { options: ['CPLP', 'PALOP', 'UE', 'Clientes Europa'] }),
    ] },
  ], { edit: true });
  add('zone-exception', 'domains', 'Zonas e firewall', 'dialog', 'Nova exceção', 'Criar exceção', [
    { fields: [
      f('ip', 'Endereço IP ou rede', 'text', { req: true, placeholder: '192.0.2.7' }),
      f('hours', 'Durante (horas)', 'number', { value: 24 }),
      f('reason', 'Motivo', 'text'),
    ] },
  ]);
  add('zone-suspend', 'domains', 'Zonas e firewall', 'dialog', 'Suspender o filtro por país', 'Suspender filtro', [
    { fields: [
      f('scope', 'Em que sites', 'choice', { options: ['Todos', 'Escolher'], value: 'Todos' }),
      f('sites', 'Sites', 'multi', { options: ['app.example.com', 'loja.example.com'], when: ['scope', 'Escolher'] }),
      f('hours', 'Durante (horas)', 'number', { value: 1, hint: 'O filtro volta sozinho.' }),
      f('reason', 'Motivo', 'text'),
    ] },
  ]);
  add('zone-group', 'domains', 'Zonas e firewall', 'dialog', 'Novo grupo de países', 'Guardar grupo', [
    { fields: [
      f('name', 'Nome', 'text', { req: true, placeholder: 'Clientes Europa' }),
      f('countries', 'Países', 'multi', { req: true, options: ['PT', 'FR', 'DE'] }),
      f('region', 'Juntar um continente ou bloco', 'select', { options: ['CPLP', 'PALOP', 'UE'] }),
      adv('desc', 'Descrição', 'text'),
    ] },
  ], { edit: true });
  ask('zone-group-delete', 'domains', 'Zonas e firewall', 'Apagar o grupo Clientes Europa?', 'Apagar grupo',
    'Os sites que já usam o grupo mantêm os seus países.',
    { gone: inText(['zone-group-delete', 'what']) });
  add('firewall-ports', 'domains', 'Zonas e firewall', 'steps', 'Países permitidos por porta', 'Aplicar na firewall', [
    sec('Portas e países',
      f('ports', 'Portas', 'multi', { options: ['Novas portas', '22 (SSH)', '5432'], value: ['22 (SSH)'] }),
      f('countries', 'Países permitidos', 'multi', { options: ['ST', 'PT', 'AO'], value: ['ST', 'PT'], hint: 'Vazio deixa entrar todos.' }),
      f('region', 'Juntar um grupo', 'select', { options: ['CPLP', 'PALOP', 'UE', 'Clientes Europa'] }),
      f('allow', 'Endereços sempre permitidos', 'tags', { placeholder: '192.0.2.7' }),
      adv('adopt', 'Aplicar também às novas portas públicas', 'switch', { value: false }),
      adv('enabled', 'Filtro por porta ligado', 'switch', { value: true }),
      adv('minutes', 'Repor se o SSH não confirmar em', 'select', { options: ['2 min', '5 min', '10 min', '15 min'], value: '5 min' })),
    sec('Rever',
      f('preview', 'O que muda', 'preview', { value: '22 (SSH): só ST e PT\nSe não houver ligação SSH nova em 5 minutos, as regras são repostas.', from: ['safe'] })),
  ], { edit: true, danger: true, gone: drop('firewall-ports', 'monitor', 'passa ao detalhe de cada porta na página') });
  ask('firewall-remove-all', 'domains', 'Zonas e firewall', 'Remover todas as regras de firewall?', 'Remover regras',
    'Todas as portas de srv-exemplo passam a aceitar ligações de qualquer país. As escolhas ficam guardadas.',
    { danger: true, gone: { ...inText(['firewall-remove-all', 'what affected']), ...drop('firewall-remove-all', 'confirm', 'pode voltar a aplicar: basta o botão') } });

  /* ───────── Limpeza ───────── */
  ask('cleanup-run', 'cleanup', 'Limpeza', 'Limpar o container loja-web agora?', 'Limpar agora',
    'Os ficheiros abrangidos pelo plano são apagados em srv-exemplo e não se recuperam.',
    { danger: true, gone: inText(['cleanup-run', 'what affected']) },
    [f('estimate', 'O que vai ser apagado', 'preview', { value: 'Ficheiros temporários: 120 MB\nRegistos antigos: 340 MB' })]);
  add('cleanup-plan', 'cleanup', 'Limpeza', 'page', 'Plano de limpeza', 'Guardar plano', [
    sec('Quando',
      f('enabled', 'Limpar automaticamente', 'switch', { value: true }),
      f('time', 'Hora', 'time', { value: '03:30', when: ['enabled', true] }),
      f('days', 'Dias', 'multi', { options: ['Dom', 'Seg', 'Ter', 'Qua', 'Qui', 'Sex', 'Sáb'], value: [], hint: 'Nenhum é todos os dias.', when: ['enabled', true] }),
      adv('dry', 'Só simular, sem apagar', 'switch', { value: false }),
      adv('parallel', 'Containers ao mesmo tempo', 'number', { value: 2 }),
      adv('timeout', 'Tempo máximo por ação (minutos)', 'number', { value: 30 })),
    sec('Dentro dos containers',
      f('type', 'Tipo de container', 'select', { options: ['PostgreSQL', 'MySQL / MariaDB', 'MongoDB', 'Redis', 'nginx', 'Node.js', 'Java', 'Python', 'PHP', 'MinIO', 'Genérico'], value: 'PostgreSQL' }),
      f('actions', 'O que limpar', 'multi', { options: ['Ficheiros temporários', 'Registos da aplicação', 'Caches de pacotes', 'Registo do Docker', 'Otimizar a base de dados', 'Libertar memória do Redis'], value: ['Ficheiros temporários'] }),
      adv('age', 'Apagar com mais de (dias)', 'number', { value: 7 }),
      adv('size', 'Esvaziar registos acima de (MB)', 'number', { value: 100 }),
      adv('paths', 'Pastas de registos', 'tags', { value: ['/var/log/app'] })),
    sec('Docker',
      f('dangling', 'Imagens sem etiqueta', 'switch', { value: true }),
      f('cache', 'Cache de construção', 'switch', { value: true }),
      f('stopped', 'Containers parados', 'switch', { value: false }),
      f('images', 'Imagens sem uso', 'switch', { value: false }),
      f('volumes', 'Volumes anónimos sem uso', 'switch', { value: false, hint: 'Apaga dados.' }),
      f('confirm', 'Escreva VOLUMES para confirmar', 'text', { req: true, match: 'VOLUMES', when: ['volumes', true] }),
      adv('cacheDays', 'Cache com mais de (dias)', 'number', { value: 7, when: ['cache', true] }),
      adv('stoppedDays', 'Containers parados há mais de (dias)', 'number', { value: 30, when: ['stopped', true] }),
      adv('imageDays', 'Imagens sem uso há mais de (dias)', 'number', { value: 30, when: ['images', true] }),
      adv('protected', 'Imagens a nunca remover', 'tags', { placeholder: 'registry.example.com/equipa/*', when: ['images', true] })),
    sec('Pastas do servidor',
      f('host', 'Pastas', 'list', { columns: ['Ativa', 'Pasta', 'Mais de (dias)', 'Nomes'], value: [['sim', '/var/tmp', '30', '*.gz, *.old']] })),
  ], { edit: true, was: ['cleanup-plan', 'cleanup-volumes-enable'], gone: drop('cleanup-volumes-enable', 'what', 'passa à frase por baixo de «Volumes anónimos sem uso»') });
  ask('cleanup-plan-reset', 'cleanup', 'Limpeza', 'Repor o plano de limpeza?', 'Repor plano',
    'O plano volta aos valores de origem. Os ajustes por serviço e container ficam.',
    { gone: inText(['cleanup-plan-reset', 'what']) });
  add('cleanup-override', 'cleanup', 'Limpeza', 'dialog', 'Ajustar a limpeza de loja-web', 'Guardar ajuste', [
    { fields: [
      f('exclude', 'Nunca limpar este container', 'switch', { value: false }),
      f('actions', 'Diferenças em relação ao plano', 'list', { columns: ['Ação', 'Estado', 'Dias', 'MB', 'Pastas'], value: [['Registos da aplicação', 'Como no plano', '', '', '']], when: ['exclude', false] }),
      f('own', 'Horário próprio', 'switch', { value: false, when: ['exclude', false] }),
      f('time', 'Hora', 'time', { value: '03:30', when: ['own', true] }),
      f('days', 'Dias', 'multi', { options: ['Dom', 'Seg', 'Ter', 'Qua', 'Qui', 'Sex', 'Sáb'], value: [], when: ['own', true] }),
      adv('type', 'Tipo do container', 'select', { options: ['Automático', 'PostgreSQL', 'MySQL / MariaDB', 'MongoDB', 'Redis', 'nginx', 'Node.js', 'Java', 'Python', 'PHP', 'MinIO', 'Genérico'], value: 'Automático' }),
      adv('note', 'Nota', 'text'),
    ] },
  ], { edit: true });

  /* ───────── Serviços partilhados ───────── */
  add('shared-service', 'shared-services', 'Serviços partilhados', 'dialog', 'Novo serviço partilhado', 'Guardar serviço', [
    { fields: [
      f('server', 'Servidor', 'select', { req: true, options: ['srv-exemplo'], value: 'srv-exemplo' }),
      f('kind', 'Tipo', 'select', { req: true, options: ['PostgreSQL', 'Redis', 'MinIO (S3)'], value: 'PostgreSQL' }),
      f('name', 'Nome', 'text', { req: true, placeholder: 'postgres-dev' }),
      f('memory', 'Memória máxima (MB)', 'number', { value: 1024 }),
      f('cpus', 'CPU máximo', 'number', { value: 2 }),
      adv('image', 'Imagem', 'text', { placeholder: 'a recomendada' }),
    ] },
  ], { edit: true, was: ['shared-service', 'shared-service-new'] });
  ask('shared-power', 'shared-services', 'Serviços partilhados', 'Parar o serviço postgres-dev?', 'Parar serviço',
    'As stacks loja e portal ficam sem base de dados até o serviço voltar a arrancar.',
    { danger: true, gone: { ...inText(['shared-power', 'what affected']), ...drop('shared-power', 'confirm', 'nenhum dado é perdido: basta o botão') } });
  ask('shared-remove', 'shared-services', 'Serviços partilhados', 'Eliminar o serviço postgres-dev?', 'Eliminar serviço',
    'O container, a rede e todos os dados são apagados, incluindo os de stacks antigas. Não se recuperam.',
    { danger: true, gone: inText(['shared-remove', 'what affected']) }, [typed('postgres-dev')]);
  ask('shared-tenant-remove', 'shared-services', 'Serviços partilhados', 'Eliminar os dados guardados da stack loja?', 'Eliminar dados',
    'Os dados que a stack loja deixou em postgres-dev são apagados e não se recuperam.',
    { danger: true, gone: inText(['shared-tenant-remove', 'what affected']) }, [typed('loja')]);
  add('stack-infra-migrate', 'stack-details', 'Serviços partilhados', 'steps', 'Mudar onde correm os serviços de loja', 'Parar e migrar', [
    sec('Serviços',
      f('services', 'Onde corre cada serviço', 'list', { columns: ['Serviço', 'Usado por', 'Onde corre'], value: [['db (PostgreSQL 16)', 'web, worker', 'Partilhado: postgres-dev']], from: ['infra'] })),
    sec('Rever',
      f('preview', 'O que vai acontecer', 'preview', { value: 'A stack loja para enquanto os dados são copiados.\ndb passa para postgres-dev; o volume antigo fica guardado.', from: ['stop', 'rules'] }),
      typed('loja')),
  ], { danger: true, edit: true, gone: drop('stack-infra-migrate', 'progress', 'o progresso passa ao painel de operações') });
})();
