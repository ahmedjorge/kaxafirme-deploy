// Formulários, diálogos e confirmações da área infra (inventário de services/app/src). Valores fictícios.
(function () {
  const FORMS = (window.FORMS ||= {});
  const f = (id, label, type = 'text', extra = {}) => ({ id, label, type, ...extra });
  const info = (id, label, value, extra = {}) => f(id, label, 'info', { value, ...extra });
  const typed = (value, extra = {}) => f('confirm', `Para confirmar, escreva ${value}`, 'text', { req: true, value: '', ...extra });
  const step = (title, ...fields) => ({ title, fields });
  function add(id, page, group, src, layout, title, submit, steps, extra = {}) {
    FORMS[id] = { title, src, page, group, layout, submit, danger: false, steps, ...extra };
  }
  // Confirmação: contexto «Afetado», texto opcional a escrever.
  function ask(id, page, group, src, title, submit, text, affected, write, extra = {}) {
    const fields = [info('what', 'Consequência', text)];
    if (affected) fields.push(info('affected', 'Afetado', affected));
    if (write) fields.push(typed(write));
    add(id, page, group, src, 'confirm', title, submit, [step('Confirmação', ...fields)], { danger: true, ...extra });
  }

  /* ───────── Servidores ───────── */
  add('server', 'servers', 'Servidores', 'ServerDialog.tsx', 'steps', 'Novo servidor', 'Adicionar servidor', [
    step('Como ligar',
      f('mode', 'Modo', 'choice', { options: ['Docker local', 'curl | sh', 'Manual'], value: 'Manual', req: true, hint: 'Só no novo; depois de escolhido não há botão Voltar.' })),
    step('Identificação',
      f('name', 'Nome Amigável', 'text', { req: true, value: 'srv-exemplo' }),
      f('envs', 'Ambientes', 'multi', { options: ['Produção', 'Testes', 'Desenvolvimento'], value: ['Produção'], hint: 'Árvore de ambientes; só no novo e com settings.manage. Muda-se depois em Settings › Ambientes.' }),
      f('local', 'Docker local', 'switch', { value: false, hint: 'Alterna entre manual e local.' })),
    step('Ligação manual',
      f('host', 'IP / Host', 'text', { req: true, value: '192.0.2.10', when: ['mode', 'Manual'] }),
      f('port', 'Porta SSH', 'number', { value: 22, hint: '1–65535', when: ['mode', 'Manual'] }),
      f('user', 'Utilizador', 'text', { value: 'root', when: ['mode', 'Manual'] }),
      f('key', 'Chave Privada SSH', 'textarea', { req: true, value: '', when: ['mode', 'Manual'], hint: 'Obrigatória ao criar, opcional ao editar. «A chave é encriptada e usada apenas para sincronização.»' }),
      f('keyFile', 'Carregar Ficheiro', 'file', { when: ['mode', 'Manual'], hint: '.pem, .key, .pub, texto' })),
    step('Instalação por comando',
      f('pHost', 'IP / Host', 'text', { req: true, value: '192.0.2.10', when: ['mode', 'curl | sh'] }),
      f('pPort', 'Porta SSH', 'number', { value: 22, when: ['mode', 'curl | sh'] }),
      f('pUser', 'Utilizador SSH', 'text', { value: 'root', when: ['mode', 'curl | sh'] }),
      f('pAuth', 'Autenticação SSH', 'choice', { options: ['Sem palavra-passe (chave SSH)', 'Com palavra-passe'], value: 'Sem palavra-passe (chave SSH)', when: ['mode', 'curl | sh'] }),
      f('pCmd', 'Comando', 'preview', { value: 'curl -fsSL https://kxf.example.com/pair/EXEMPLO | sh', when: ['mode', 'curl | sh'], hint: '«Gerar comando», «Copiar comando»; «Aguardando instalação. Expira em HH:MM»; verifica a cada 2 s e fecha sozinho.' })),
    step('Testar',
      f('test', 'Testar conexão', 'preview', { value: 'SSH: ligado · Docker: disponível', hint: 'Botão opcional antes de guardar.' })),
  ], { edit: true, intro: 'Configure uma ligação local ou por SSH e confirme o acesso ao Docker.' });

  ask('server-delete', 'servers', 'Servidores', 'Servers.tsx, ServerDetails.tsx', 'Remover servidor?', 'Remover servidor', 'O servidor é removido do KaxaFirme.', 'Servidor: srv-exemplo', 'srv-exemplo');

  ask('minio-install-quick', 'servers', 'Servidores', 'hooks/use-install-minio', 'Instalar MinIO neste servidor?', 'Instalar MinIO',
    'Cria/atualiza o container kaxafirme-minio, abre a porta 3154 (a consola 3155 fica só no servidor) e regista o storage. Progresso no painel de operações, depois sincroniza. Sem opções.', 'Servidor: srv-exemplo', null, { danger: false });

  add('minio-prepare', 'storage', 'Servidores', 'MinioInstallDialog.tsx', 'page', 'Preparar novo servidor MinIO', 'Usar dados no novo destino', [
    step('Servidor',
      f('kind', 'Tipo de servidor', 'choice', { options: ['Ubuntu com sudo (systemd)', 'Sem sudo (modo leve, apenas Bash)'], value: 'Ubuntu com sudo (systemd)' }),
      f('name', 'Nome no KaxaFirme', 'text', { value: 'MinIO externo' }),
      f('domain', 'Domínio ou IP público', 'text', { value: 's3.example.com', hint: 'Não aparece quando é feito pelo agente.' })),
    step('Portas e bucket',
      f('apiPort', 'Porta API/S3', 'number', { value: 3154 }),
      f('consolePort', 'Porta do console', 'number', { value: 3155 }),
      f('bucket', 'Bucket', 'text', { value: 'kaxafirme' }),
      f('https', 'Endpoint público com HTTPS', 'switch', { value: true, hint: 'Não aparece quando é feito pelo agente.' })),
    step('Credenciais',
      f('access', 'Access Key', 'text', { value: '' }),
      f('secret', 'Secret Key', 'password', { value: '', hint: '«Gerar novas» cria ambas no navegador.' }),
      f('cmd', 'Comando de instalação', 'preview', { value: '# comando gerado (só leitura)' }),
      info('endpoint', 'Endpoint que será cadastrado', 'https://s3.example.com:3154')),
  ], { intro: 'Também «Preparar MinIO neste servidor»; usado por Storage e pelo gestor de storage do agente.' });

  add('terminal', 'server-details', 'Servidores', 'ServerTerminalDialog.tsx', 'page', 'Terminal: srv-exemplo', 'Fechar terminal', [
    step('Sessão', info('state', 'Estado', 'a ligar · ligado · erro · fechado'), f('term', 'Terminal', 'code', { value: '$ ', hint: 'Expandir, religar, fechar.' })),
  ], { intro: 'Não é um formulário: sessão interativa.' });

  ask('discovered-stack-remove', 'server-details', 'Servidores', 'ServerDetails.tsx', 'Remover stack descoberta?', 'Remover stack Docker',
    'Remove os containers, redes e volumes da stack Docker "loja". Imagens ficam preservadas. Uma só confirmação, sem contagem decrescente.', 'Servidor: srv-exemplo · Stack: loja', 'loja');
  ask('discovered-stack-adopt', 'server-details', 'Servidores', 'ServerDetails.tsx', 'Adicionar à gestão', 'Adicionar stack à gestão',
    'Cria uma stack manual a partir da descoberta. Hoje executa sem confirmação (ação de menu).', 'Stack: loja', null, { danger: false });

  add('process-signal', 'server-details', 'Processos', 'ServerProcessesPanel.tsx', 'confirm', 'Terminar processo?', 'Enviar sinal', [
    step('Confirmação',
      f('signal', 'Sinal', 'choice', { options: ['Pausar processo', 'Continuar', 'Terminar', 'Forçar paragem'], value: 'Terminar', hint: 'Pausar e Continuar não pedem confirmação. Bloqueado para PID ≤ 1.' }),
      info('proc', 'Processo', 'PID 4211 · node server.js · deploy'),
      typed('o PID', { when: ['signal', 'Forçar paragem'] })),
  ], { danger: true, intro: 'Aviso final: «Sinal enviado ao processo.»' });

  /* ───────── Acesso ao servidor ───────── */
  ask('client-decide', 'server-details', 'Acesso ao servidor', 'server-access/ClientsSection', 'KaxaFirme neste servidor', 'Aceitar KaxaFirme',
    'Aceitar, Recusar ou Levantar banimento (este via cofre). Aceitar e Recusar não pedem confirmação.', 'kxf-exemplo · operador', null, { danger: false });
  add('client-ban', 'server-details', 'Acesso ao servidor', 'vault/BanClientDialog.tsx', 'dialog', 'Banir KaxaFirme', 'Banir KaxaFirme', [
    step('Banimento', info('who', 'KaxaFirme', 'kxf-exemplo · operador'), f('reason', 'Motivo do banimento', 'textarea', { req: true, value: 'Computador perdido ou roubado', hint: 'Máx. 500' })),
  ], { danger: true });
  add('client-otp-code', 'server-details', 'Acesso ao servidor', 'server-access/ClientsSection', 'dialog', 'Pedir acesso por email', 'Validar código', [
    step('Código', info('req', 'Passo 1', '«Pedir código por email»'), f('code', 'Código (8 dígitos)', 'text', { req: true, value: '', hint: 'Vale 10 minutos.' })),
  ], { intro: 'Quando este KaxaFirme ainda não está aprovado.' });
  add('otp-emails', 'server-details', 'Acesso ao servidor', 'server-access/OtpEmailsDialog', 'dialog', 'Códigos por email', 'Guardar emails de OTP', [
    step('Destinatários',
      f('copy', 'Copiar email do KaxaFirme', 'switch', { value: false, hint: 'Botão que copia e guarda de imediato.' }),
      f('emails', 'Emails que recebem o código', 'textarea', { value: 'operacoes@example.com', hint: 'Um por linha, máx. 20.' })),
    step('SMTP',
      f('host', 'Servidor SMTP', 'text', { value: 'smtp.example.com', hint: 'Obrigatório se houver emails.' }),
      f('from', 'Remetente', 'email', { value: 'kxf@example.com' }),
      f('user', 'Utilizador SMTP', 'text', { value: 'kxf@example.com' }),
      f('pass', 'Palavra-passe SMTP', 'password', { value: '' }),
      f('clearPass', 'Remover a palavra-passe guardada', 'switch', { value: false, hint: 'Só se houver uma guardada.' }),
      f('port', 'Porta', 'number', { value: 587, adv: true }),
      f('security', 'Segurança', 'select', { options: ['STARTTLS', 'TLS', 'Sem cifra (só relay local)'], value: 'STARTTLS', adv: true })),
  ], { edit: true });
  add('ssh-held-login', 'server-details', 'Acesso ao servidor', 'server-access/SshSessions', 'dialog', 'Logins SSH retidos', 'Aprovar login', [
    step('Login retido', info('login', 'Login', 'deploy de 192.0.2.44'), f('code', 'Código', 'text', { value: '' }),
      f('decision', 'Decisão', 'choice', { options: ['Aprovar / Validar código', 'Recusar'], value: 'Aprovar / Validar código', hint: 'Recusar não pede confirmação.' })),
  ]);
  ask('ssh-session-kill', 'server-details', 'Acesso ao servidor', 'server-access/SshSessions', 'Terminar a sessão SSH?', 'Terminar sessão',
    'A sessão de deploy a partir de 192.0.2.44 é cortada de imediato. Sem texto a escrever.', 'Servidor: srv-exemplo');
  add('gate-whatsapp', 'server-details', 'Acesso ao servidor', 'server-access/GateSteps (WhatsAppLink)', 'steps', 'Segundo fator: WhatsApp', 'Guardar WhatsApp', [
    step('Ligar', info('state', 'Estado', 'Não ligado'), f('qr', 'QR / código de ligação', 'preview', { value: '[QR]', hint: '«Mostrar QR», «Atualizar ligação», «Enviar WhatsApp de teste».' })),
    step('Grupo e configuração manual',
      f('copy', 'Copiar WhatsApp do KaxaFirme', 'switch', { value: false }),
      f('url', 'Endereço da Evolution API', 'url', { value: 'https://evolution.example.com', adv: true }),
      f('instance', 'Instância', 'text', { value: 'kxf-exemplo', adv: true }),
      f('apiKey', 'Chave da API', 'password', { value: '', adv: true }),
      f('clearKey', 'Remover a chave guardada', 'switch', { value: false, adv: true }),
      f('jid', 'Grupo que recebe os códigos SSH', 'text', { value: '120363000000000000@g.us', hint: 'Formato JID \\d+(-\\d+)?@g.us; Guardar desativado em agente antigo.' })),
  ], { edit: true });
  ask('gate-master-key', 'server-details', 'Acesso ao servidor', 'server-access/GateSteps', 'Chave mestra de emergência', 'Gerar e descarregar chave mestra',
    'Gera e descarrega a chave. «Gerar nova chave e descarregar» invalida a anterior e hoje não pede confirmação.', 'Servidor: srv-exemplo');
  add('gate-console', 'server-details', 'Acesso ao servidor', 'server-access/GateSteps', 'dialog', 'Consola do fornecedor', 'Guardar consola', [
    step('Consola', f('note', 'Nota', 'text', { value: 'Consola web do fornecedor' }), f('ok', 'Confirmo que consigo aceder a este servidor pela consola do fornecedor', 'switch', { req: true, value: false })),
  ]);
  add('gate-activate', 'server-details', 'Acesso ao servidor', 'server-access/GateSteps', 'page', 'Segundo fator no login SSH: ativar', 'Ativar em observação', [
    step('Estado', info('state', 'Estado', 'Desligado · Observação · Obrigatório (· não instalado)'),
      info('need', 'Requisitos', 'Mínimo 2 fatores, um deles email ou WhatsApp. Passos: email, WhatsApp, chave mestra, consola, ativar.'),
      f('mode', 'Ação', 'choice', { options: ['Ativar em observação', 'Ativar modo obrigatório', 'Desativar'], value: 'Ativar em observação', hint: 'Desativar não pede confirmação.' })),
    step('Opções avançadas',
      f('fail', 'Se o verificador não responder', 'choice', { options: ['Falha aberta: deixa entrar (recomendado)', 'Falha fechada: recusa'], value: 'Falha aberta: deixa entrar (recomendado)', adv: true }),
      f('wait', 'Espera por aprovação (segundos)', 'number', { value: 120, hint: '15–600', adv: true }),
      f('emergency', 'Utilizadores de emergência (nunca esperam)', 'tags', { value: ['root'], adv: true }),
      f('sync', 'Sincronizar a chave deste KaxaFirme', 'switch', { value: false, adv: true }),
      f('recovery', 'Se ficar sem acesso', 'preview', { value: '# comando de recuperação', hint: 'Há reversão automática (deadman).' })),
  ], { danger: true });
  add('ssh-key', 'server-details', 'Acesso ao servidor', 'server-access/SshKeysTab', 'dialog', 'Autorizar chave SSH', 'Guardar chave', [
    step('Chave',
      f('name', 'Nome da chave', 'text', { req: true, value: 'portátil-operações', hint: 'Máx. 120' }),
      f('user', 'Utilizador SSH', 'select', { req: true, options: ['root', 'deploy'], value: 'deploy', hint: 'Só ao autorizar (e em Atribuir).' }),
      f('pub', 'Chave pública SSH', 'textarea', { req: true, value: 'ssh-ed25519 AAAA... exemplo', hint: '«Use apenas a chave pública. Nunca cole uma chave privada.» Só ao autorizar.' })),
  ], { edit: true, intro: '«Nomear chave SSH» só pede o nome; «Atribuir» copia a chave para outro utilizador.' });
  ask('ssh-key-revoke', 'server-details', 'Acesso ao servidor', 'server-access/SshKeysTab', 'Revogar esta chave SSH?', 'Revogar chave',
    'Remove a chave autorizada.', 'Utilizador: deploy · Impressão digital: SHA256:exemplo · Ficheiro: ~/.ssh/authorized_keys', 'deploy');

  /* ───────── Containers ───────── */
  ask('container-action', 'resources', 'Containers', 'resources/use-container-actions', 'Remover loja-web', 'Confirmar ação no container',
    'Confirma Parar, Kill, Remover, Recriar, Pull & recriar (stack) e Pausar; nas arriscadas (Kill, Remover, Recriar) pede o nome, ou CONFIRMAR em massa. Iniciar e Reiniciar não confirmam. Remover: «Os volumes não são apagados.»', 'Servidor: srv-exemplo · Stack: loja · Container: loja-web', 'loja-web');
  ask('container-pull-recreate', 'resources', 'Containers', 'hooks/use-pull-recreate', 'Pull e recriar loja-web?', 'Pull e recriar',
    'Descarrega as imagens e, se forem diferentes, recria os containers a partir da stack (breve interrupção, volumes mantidos). Só stacks geridas.', 'Servidor: srv-exemplo · Stack: loja', 'loja-web', { intro: 'Vários containers: escrever CONFIRMAR.' });
  add('container-networks', 'resources', 'Containers', 'ContainerNetworksDialog.tsx', 'dialog', 'Redes de loja-web', 'Ligar container à rede', [
    step('Ligadas', info('list', 'Redes atuais', 'wnet · 192.0.2.5 · aliases: web (editar aliases / desligar)')),
    step('Ligar a outra rede', f('network', 'Rede', 'select', { req: true, options: ['wnet', 'backend'], value: 'backend' }), f('aliases', 'Aliases', 'tags', { value: ['web'], hint: 'Enter ou vírgula. Em edição: «Guardar aliases». «Se for recriado, volta às redes do Compose.»' })),
  ], { edit: true, intro: 'Container protegido: só leitura.' });
  ask('container-network-disconnect', 'resources', 'Containers', 'ContainerNetworksDialog.tsx, ContainerBadges.tsx', 'Desligar loja-web da rede backend?', 'Desligar da rede',
    'O container deixa de comunicar por esta rede e pelos seus aliases.', 'Servidor: srv-exemplo · Stack: loja', 'backend');
  add('port-publish', 'resources', 'Containers', 'ContainerPortBinding.tsx', 'dialog', 'Publicar porta', 'Publicar porta', [
    step('Porta',
      info('active', 'Publicações ativas', '8080 → 80 (remover pelo ícone do lixo, sem confirmação)'),
      info('cport', 'Porta do container', '80'),
      f('hport', 'Porta no servidor', 'number', { req: true, value: 8081, hint: '1–65535, com verificação de disponibilidade.' }),
      f('how', 'Como', 'choice', { options: ['Encaminhamento (recomendado)', 'Direto (recria o serviço)'], value: 'Encaminhamento (recomendado)' }),
      f('where', 'Onde', 'choice', { options: ['Túnel SSH (recomendado, TCP)', 'Servidor da stack'], value: 'Túnel SSH (recomendado, TCP)' }),
      f('life', 'Duração', 'choice', { options: ['Temporária', 'Stand-by', 'Permanente'], value: 'Temporária' }),
      f('minutes', 'Minutos', 'number', { value: 60, when: ['life', 'Temporária'], hint: '1–10080; atalhos 1h, 6h, 24h, 7 dias.' }),
      f('idle', 'Minutos sem uso', 'number', { value: 15, when: ['life', 'Stand-by'], hint: '1–1440; atalhos 5, 15, 30 min, 1h.' })),
  ]);
  add('image-create', 'resources', 'Containers', 'CreateImageDialog.tsx', 'dialog', 'Criar imagem', 'Criar imagem', [
    step('Imagem',
      f('registry', 'Registry', 'select', { req: true, options: ['conta-exemplo (Docker Hub)'], value: 'conta-exemplo (Docker Hub)', hint: 'Fica vazio sem conta e não há ligação para a criar.' }),
      f('repo', 'Repositório', 'text', { req: true, value: 'exemplo/loja-web' }),
      f('tag', 'Tag', 'text', { value: 'snapshot' }),
      f('ref', 'Referência', 'preview', { value: 'docker.io/exemplo/loja-web:snapshot' }),
      f('volumes', 'Incorporar dados de volumes', 'switch', { value: false }),
      f('publish', 'Publicar no registry depois de criar', 'switch', { value: false, hint: 'O botão passa a «Criar e publicar».' }),
      f('removeLocal', 'Remover a imagem do servidor depois de publicada', 'switch', { value: false })),
  ]);
  add('image-publish', 'resources', 'Imagens', 'CreateImageDialog.tsx (PublishImageDialog)', 'dialog', 'Publicar imagem', 'Publicar imagem', [
    step('Destino', f('registry', 'Registry', 'select', { req: true, options: ['conta-exemplo (Docker Hub)'], value: 'conta-exemplo (Docker Hub)' }), f('removeLocal', 'Remover a imagem do servidor depois de publicada', 'switch', { value: false })),
  ]);
  add('database-download', 'resource-details', 'Containers', 'DatabaseDownloadDialog.tsx', 'page', 'Descarregar dados', 'Descarregar dados', [
    step('Modo', f('tab', 'O que quer', 'choice', { options: ['Backup (dump)', 'Dados CSV / JSON'], value: 'Backup (dump)' })),
    step('Dump',
      f('scope', 'O que descarregar', 'select', { options: ['Todas as bases de dados', 'Uma base de dados', 'Várias bases de dados', 'Objetos específicos'], value: 'Uma base de dados', when: ['tab', 'Backup (dump)'] }),
      f('db', 'Base de dados', 'select', { options: ['loja', 'analytics'], value: 'loja', when: ['tab', 'Backup (dump)'] }),
      f('dbs', 'Bases de dados a exportar', 'multi', { options: ['loja', 'analytics'], value: ['loja'], when: ['scope', 'Várias bases de dados'], hint: 'Com filtro e tamanhos.' }),
      f('objects', 'Esquemas, tabelas, utilizadores ou coleções', 'picker', { options: ['public.clientes', 'public.pedidos'], value: [], when: ['scope', 'Objetos específicos'] }),
      f('users', 'Incluir utilizadores e permissões', 'switch', { value: false, when: ['tab', 'Backup (dump)'] }),
      f('gzip', 'Comprimir (gzip)', 'switch', { value: true, when: ['tab', 'Backup (dump)'] }),
      f('custom', 'Formato personalizado do pg_dump (-Fc, para pg_restore)', 'switch', { value: false, when: ['scope', ['Uma base de dados', 'Várias bases de dados']] })),
    step('Dados',
      f('dataDb', 'Base de dados', 'select', { options: ['loja', 'analytics'], value: 'loja', when: ['tab', 'Dados CSV / JSON'] }),
      f('table', 'Tabela / Coleção', 'picker', { options: ['clientes', 'pedidos'], value: 'clientes', when: ['tab', 'Dados CSV / JSON'] }),
      f('format', 'Formato', 'choice', { options: ['CSV', 'JSON'], value: 'CSV', when: ['tab', 'Dados CSV / JSON'] }),
      f('limit', 'Limite de linhas (opcional)', 'number', { value: '', when: ['tab', 'Dados CSV / JSON'], hint: 'Vazio = todas.' })),
  ], { intro: 'Componente partilhado com a área de backups.' });
  add('database-recovery', 'resource-details', 'Containers', 'DatabaseRecoveryDialog.tsx', 'dialog', 'Verificar e recuperar base', 'Executar operação', [
    step('Operação',
      f('op', 'Operação', 'select', { req: true, options: ['Executar mongod --repair', 'Verificar com pg_amcheck', 'Reconstruir índices', 'Verificar AOF', 'Reparar AOF', 'Verificar RDB'], value: 'Verificar com pg_amcheck', hint: 'A lista depende do motor (MongoDB, PostgreSQL, Redis).' }),
      info('desc', 'Efeito', 'Descrição própria de cada operação (paragem do serviço, cópia do volume, possível perda de dados).'),
      typed('o nome do container', { hint: 'Nas operações que alteram ou param o serviço.' })),
  ], { danger: true });

  /* ───────── Restauros ───────── */
  add('container-restore', 'resources', 'Restauros', 'container-restore/ContainerRestoreDialog', 'steps', 'Restaurar container', 'Confirmar Restauro', [
    step('Origem',
      f('mode', 'Modo', 'choice', { options: ['Restauro padrão', 'Ao vivo', 'Ficheiro descarregado', 'Comando customizado'], value: 'Restauro padrão' }),
      f('tab', 'Backups', 'choice', { options: ['Deste container', 'Todos os compatíveis'], value: 'Deste container', when: ['mode', ['Restauro padrão', 'Comando customizado']] }),
      f('backup', 'Backup', 'picker', { options: ['loja-diario 2027-01-01 03:00'], value: '', when: ['mode', ['Restauro padrão', 'Comando customizado']], hint: 'Procurar por ficheiro ou target.' }),
      f('command', 'Comando', 'code', { value: 'psql -U postgres -f backup.sql', when: ['mode', 'Comando customizado'] })),
    step('Ficheiro descarregado',
      f('file', 'Ficheiro descarregado', 'file', { when: ['mode', 'Ficheiro descarregado'], hint: '.sql .dump .archive .tar .gz .csv .json' }),
      f('fmt', 'Formato', 'select', { options: ['Dump SQL', 'PostgreSQL personalizado (pg_restore)', 'Arquivo MongoDB', 'Pacote TAR com utilizadores', 'CSV', 'JSON'], value: 'Dump SQL', when: ['mode', 'Ficheiro descarregado'] }),
      f('targetDb', 'Base de dados de destino', 'text', { value: 'loja', when: ['mode', 'Ficheiro descarregado'] }),
      f('targetSchema', 'Esquema de destino', 'text', { value: 'public', when: ['fmt', ['CSV', 'JSON']], hint: 'PostgreSQL.' }),
      f('targetTable', 'Tabela / Coleção de destino', 'text', { value: 'clientes', when: ['fmt', ['CSV', 'JSON']] }),
      f('gz', 'Ficheiro comprimido (gzip)', 'switch', { value: false, when: ['mode', 'Ficheiro descarregado'] }),
      f('restoreUsers', 'Restaurar utilizadores e permissões', 'switch', { value: false, when: ['fmt', ['Pacote TAR com utilizadores', 'Arquivo MongoDB']] }),
      f('drop', 'Apagar objetos existentes antes do restauro', 'switch', { value: false, when: ['fmt', ['PostgreSQL personalizado (pg_restore)', 'Arquivo MongoDB', 'Pacote TAR com utilizadores']] })),
    step('Ao vivo: de onde e o quê',
      f('source', 'De que container?', 'picker', { options: ['loja-db-testes'], value: '', when: ['mode', 'Ao vivo'], hint: 'Pesquisa e «Atualizar origens»; PostgreSQL, MySQL, MongoDB.' }),
      f('scope', 'O que restaurar?', 'choice', { options: ['Tudo', 'Escolher', 'Uma base', 'Só tabelas/coleções'], value: 'Tudo', when: ['mode', 'Ao vivo'], hint: 'PostgreSQL: Tudo/Escolher; MySQL e MongoDB: Tudo/Uma base/Só tabelas.' }),
      f('pgObjects', 'Bases, esquemas, tabelas e utilizadores', 'picker', { options: ['loja', 'loja.public', 'loja.public.clientes'], value: [], when: ['scope', 'Escolher'] }),
      f('srcDb', 'Base de dados de origem', 'select', { options: ['loja'], value: 'loja', when: ['scope', ['Uma base', 'Só tabelas/coleções']] }),
      f('tables', 'Tabelas / coleções', 'multi', { options: ['clientes', 'pedidos'], value: [], when: ['scope', 'Só tabelas/coleções'] }),
      f('content', 'Conteúdo', 'choice', { options: ['Estrutura e dados', 'Só dados', 'Só estrutura'], value: 'Estrutura e dados', when: ['mode', 'Ao vivo'], hint: 'MySQL, ou âmbito Tudo.' })),
    step('Ao vivo: destino e opções',
      f('mapping', 'Onde colocar no destino?', 'list', { columns: ['Origem', 'Nome no destino', 'Esquema (PostgreSQL)', 'Estado'], value: [['loja', 'loja', 'public', 'Existente · será substituído']], when: ['mode', 'Ao vivo'] }),
      f('pgOpts', 'Opções do comando (PostgreSQL)', 'multi', { adv: true, when: ['mode', 'Ao vivo'], options: ['Apagar antes de criar', 'Ignorar o dono dos objetos', 'Ignorar permissões (GRANT/REVOKE)', 'Sem comentários', 'Sem tablespaces', 'Dados como INSERT', 'Aspas em todos os nomes', 'Desativar triggers ao carregar dados', 'Parar no primeiro erro'], value: ['Apagar antes de criar', 'Ignorar o dono dos objetos', 'Ignorar permissões (GRANT/REVOKE)'] }),
      f('myOpts', 'Opções do comando (MySQL)', 'multi', { adv: true, when: ['mode', 'Ao vivo'], options: ['Apagar tabelas antes de criar', 'Incluir rotinas', 'Incluir eventos', 'BLOBs em hexadecimal', 'Sem triggers', 'Sem comentários', 'Continuar apesar dos erros'], value: ['Apagar tabelas antes de criar'] }),
      f('mongoOpts', 'Opções do comando (MongoDB)', 'multi', { adv: true, when: ['mode', 'Ao vivo'], options: ['Apagar coleções antes de restaurar', 'Parar no primeiro erro', 'Não recriar índices'], value: ['Apagar coleções antes de restaurar', 'Parar no primeiro erro'] }),
      f('flags', 'Outras flags do pg_dump / mysqldump / mongodump', 'text', { adv: true, value: '', when: ['mode', 'Ao vivo'], hint: 'Há «Repor».' }),
      f('preview', 'Comandos', 'preview', { value: 'pg_dump ... | psql ...', when: ['mode', 'Ao vivo'] })),
    step('Confirmar', info('warn', 'Dupla confirmação', 'Duas confirmações; escreve-se o nome do container.'), typed('loja-db'), info('progress', 'Depois', 'Barra de progresso e registos; «Tentar Novamente».')),
  ], { danger: true });
  add('volume-restore', 'resources', 'Restauros', 'VolumeRestoreDialog.tsx', 'page', 'Restaurar volume', 'Confirmar Restauro', [
    step('Origem',
      f('source', 'Origem', 'choice', { options: ['Próprios', 'Outros backups', 'Volumes', 'Link', 'Ficheiro'], value: 'Próprios' }),
      f('backup', 'Backup', 'picker', { options: ['uploads 2027-01-01 03:00'], value: '', when: ['source', ['Próprios', 'Outros backups']] }),
      f('volume', 'Volume de origem', 'picker', { options: ['loja_uploads_old'], value: '', when: ['source', 'Volumes'] }),
      f('url', 'URL (TAR/TAR.GZ)', 'url', { value: 'https://files.example.com/vol.tar.gz', when: ['source', 'Link'] }),
      f('file', 'Ficheiro', 'file', { when: ['source', 'Ficheiro'], hint: '.tar .tar.gz .tgz' }),
      f('preventive', 'Criar backup preventivo do volume antes do restauro', 'switch', { value: true, hint: 'No código só se aplica aos backups com target correspondente.' }),
      info('warn', 'Aviso', 'Os containers que usam o volume são parados (aviso só visível em Link e Ficheiro).')),
    step('Confirmar', info('two', 'Dupla confirmação', 'Segunda confirmação escreve CONFIRMAR.'), typed('o nome do volume')),
  ], { danger: true });
  add('backup-restore', 'backups', 'Restauros', 'RestoreDialog.tsx', 'dialog', 'Restaurar Backup', 'Confirmar Restauro', [
    step('Restauro',
      f('from', 'Origem (sem backup escolhido)', 'choice', { options: ['Ficheiro local', 'Link/URL'], value: 'Ficheiro local' }),
      f('target', 'Target de destino', 'select', { options: ['loja-diario'], value: 'loja-diario' }),
      f('file', 'Ficheiro', 'file', { when: ['from', 'Ficheiro local'], hint: 'Limite 10 GB.' }),
      f('url', 'URL', 'url', { value: 'https://files.example.com/dump.sql.gz', when: ['from', 'Link/URL'] }),
      f('dest', 'Destino (com backup)', 'choice', { options: ['Target original', 'Restaurar para volume diferente', 'Preparar noutro servidor'], value: 'Target original', hint: '«Preparar noutro servidor» só em backups físicos.' }),
      f('destVolume', 'Volume destino / Regra de destino', 'select', { options: ['loja_uploads_new'], value: '', when: ['dest', ['Restaurar para volume diferente', 'Preparar noutro servidor']] }),
      f('preventive', 'Criar backup preventivo antes do restauro', 'switch', { value: true })),
  ], { danger: true, intro: 'Usado só pela página Backups. Não há qualquer confirmação; botões «Restaurar Link» / «Restaurar Upload».' });

  /* ───────── Volumes, redes, imagens ───────── */
  add('volume', 'resources', 'Volumes e redes', 'DockerResourcesDialog.tsx (VolumeForm), resources/FormShell', 'dialog', 'Novo volume', 'Criar volume', [
    step('Volume',
      f('server', 'Servidor', 'select', { req: true, options: ['srv-exemplo'], value: 'srv-exemplo', hint: 'Bloqueado ao recriar; só servidores não offline.' }),
      f('name', 'Nome', 'text', { value: 'loja_uploads' }),
      f('driver', 'Driver', 'text', { value: 'local', hint: 'Texto livre.' }),
      f('labels', 'Labels (key=value)', 'env', { value: [['com.example.owner', 'ops']] }),
      f('options', 'Driver options (key=value)', 'env', { value: [] }),
      f('force', 'Force recriar', 'switch', { value: false, hint: 'Só ao recriar.' })),
  ], { edit: true, intro: 'Em edição chama-se «Recriar volume» e apaga os dados.' });
  add('network', 'resources', 'Volumes e redes', 'DockerResourcesDialog.tsx (NetworkForm), resources/FormShell', 'dialog', 'Nova rede', 'Criar rede', [
    step('Rede',
      f('server', 'Servidor', 'select', { req: true, options: ['srv-exemplo'], value: 'srv-exemplo' }),
      f('name', 'Nome', 'text', { value: 'backend' }),
      f('driver', 'Driver', 'text', { value: 'bridge' }),
      f('subnet', 'Subnet / gama de IPs', 'text', { value: '172.30.0.0/16' }),
      f('ipRange', 'IP range', 'text', { value: '172.30.5.0/24' }),
      f('gateway', 'Gateway', 'text', { value: '172.30.0.1' }),
      f('internal', 'Interna', 'switch', { value: false, adv: true }),
      f('attachable', 'Attachable', 'switch', { value: false, adv: true }),
      f('ipv6', 'IPv6', 'switch', { value: false, adv: true }),
      f('labels', 'Labels (key=value)', 'env', { value: [], adv: true }),
      f('options', 'Driver options (key=value)', 'env', { value: [], adv: true }),
      f('force', 'Force recriar', 'switch', { value: false, hint: 'Só ao recriar.' })),
  ], { edit: true, intro: '«Recriar rede» desliga os containers e não pede confirmação. bridge/host/none bloqueadas.' });
  ask('volume-recreate', 'resources', 'Volumes e redes', 'resources/ResourceVolumes, DetailActions', 'Recriar volume?', 'Recriar volume',
    'Os dados são apagados. Duas confirmações com 10 s de contagem; a segunda exige CONFIRMAR.', 'Servidor: srv-exemplo · Volume: loja_uploads', 'loja_uploads e depois CONFIRMAR');
  ask('volume-remove', 'resources', 'Volumes e redes', 'resources/ResourceVolumes, DetailActions', 'Remover volume?', 'Remover volume',
    'Dupla confirmação com contagem de 10 s; «os dados serão perdidos». Em massa só volumes livres.', 'Servidor: srv-exemplo · Volume: loja_uploads', 'loja_uploads e depois CONFIRMAR');
  ask('volume-clear', 'resources', 'Volumes e redes', 'hooks (useClearVolume), ContainerBadges.tsx', 'Limpar os dados do volume loja_uploads?', 'Limpar dados do volume',
    'Dupla confirmação; se houver containers em execução, uma terceira «Limpar mesmo assim» (CONFIRMAR, 10 s).', 'Servidor: srv-exemplo · Volume: loja_uploads', 'CONFIRMAR');
  ask('volume-file-delete', 'resources', 'Volumes e redes', 'DockerResourcesDialog.tsx (VolumeFilesDialog)', 'Eliminar ficheiro do volume?', 'Eliminar ficheiro',
    'O ficheiro é removido definitivamente. Dupla confirmação; exige permissão de apagar ficheiros de volumes.', 'Servidor: srv-exemplo · Volume: loja_uploads', 'relatorio.csv');
  ask('network-remove', 'resources', 'Volumes e redes', 'resources/ResourceNetworks, DetailActions', 'Remover rede?', 'Remover rede',
    'Remove a rede Docker (individual ou em massa; só sem utilização).', 'Servidor: srv-exemplo · Rede: backend', 'backend');
  ask('image-remove', 'resources', 'Imagens', 'resources/ResourceImages, DetailActions', 'Remover imagem?', 'Remover imagem',
    'Remove a imagem do servidor (individual ou em massa).', 'Servidor: srv-exemplo', 'o nome da imagem ou CONFIRMAR');

  add('classify', 'resources', 'Classificação', 'resources/ClassifyDialog', 'dialog', 'Classificar volume', 'Aplicar tipo', [
    step('Tipo',
      info('current', 'Classificação atual', 'PostgreSQL (automática)'),
      f('kind', 'Tipo', 'picker', { options: ['KSYS', 'PostgreSQL', 'MySQL', 'MariaDB', 'MongoDB', 'Redis', 'MinIO (S3)', 'RabbitMQ', 'Sem classificação', 'Repor automático'], value: 'PostgreSQL', hint: 'Cerca de 50 tipos com pesquisa; o clique grava de imediato. Também para imagem e container.' })),
  ], { edit: true });
  add('classify-kind', 'resources', 'Classificação', 'resources/ClassifyDialog', 'dialog', 'Novo tipo', 'Criar e aplicar', [
    step('Tipo', f('name', 'Nome', 'text', { req: true, value: 'Loja API', hint: 'Máx. 40' }), f('logo', 'Logótipo', 'file', { hint: 'png, jpeg, webp, gif, svg; reduzido a 128 px.' })),
  ], { edit: true, intro: 'Ao editar: «Guardar tipo».' });
  ask('classify-kind-delete', 'resources', 'Classificação', 'resources/ClassifyDialog', 'Eliminar o tipo Loja API?', 'Eliminar tipo',
    'O tipo personalizado é eliminado (ícones visíveis só ao passar o rato).', null, 'Loja API');

  /* ───────── Publicação de domínios ───────── */
  add('container-domains', 'resources', 'Publicação', 'ContainerDomains.tsx', 'steps', 'Publicar domínios', 'Publicar domínios', [
    step('Origem', f('src', 'Modo', 'choice', { options: ['Manual', 'publish.template', 'Automática'], value: 'Manual', hint: 'Só em novas publicações de containers com stack.' })),
    step('Domínios',
      f('container', 'Container', 'select', { options: ['loja-web'], value: 'loja-web', hint: 'Quando há várias opções.' }),
      f('name', 'Nome da configuração', 'text', { req: true, value: 'loja.example.com', hint: 'Bloqueado ao editar; automático a partir do domínio.' }),
      f('domains', 'Domínios', 'textarea', { req: true, value: 'loja.example.com' }),
      f('check', 'Verificar domínios', 'preview', { value: 'loja.example.com · Aponta para este servidor · Disponível' }),
      f('replace', 'Substituir o que já usa estes domínios', 'switch', { value: false, hint: 'Só quando o domínio já está em uso.' }),
      f('alias', 'Alias na wnet', 'select', { options: ['loja-web'], value: 'loja-web' }),
      f('port', 'Porta do upstream', 'select', { options: ['80', '3000'], value: '80' })),
    step('Segurança',
      f('ssl', 'SSL', 'select', { options: ['Sem SSL', 'Let’s Encrypt', 'Bindnet SSL', 'Autoassinado'], value: 'Let’s Encrypt', hint: 'Consoante o que o destino suporta.' }),
      f('force', 'Obrigar HTTPS e redirecionar HTTP', 'switch', { value: true }),
      f('zones', 'Zonas de acesso', 'choice', { options: ['Zonas por omissão do servidor', 'Todos os países', 'Escolher países'], value: 'Zonas por omissão do servidor', hint: 'Ao editar: «Manter as zonas atuais».' }),
      f('countries', 'Países', 'multi', { options: ['ST', 'PT', 'AO', 'CV'], value: ['ST'], when: ['zones', 'Escolher países'], hint: 'Atalhos por região e pesquisa.' }),
      f('upload', 'Upload máximo (MB)', 'number', { value: 100, adv: true }),
      f('tConnect', 'Conexão (s)', 'number', { value: 10, adv: true }),
      f('tRead', 'Leitura (s)', 'number', { value: 3600, adv: true }),
      f('tSend', 'Envio (s)', 'number', { value: 3600, adv: true }),
      f('ws', 'Ativar WebSocket', 'switch', { value: true, adv: true }),
      f('directives', 'Diretivas adicionais para location /', 'list', { columns: ['Diretiva'], value: [], adv: true, hint: 'Não no servidor local.' })),
    step('Revisão', f('nginx', 'Pré-visualização nginx', 'preview', { value: 'server { server_name loja.example.com; ... }' })),
  ], { edit: true, intro: 'Só aparece se o container estiver na wnet com porta TCP. Passos: Anterior / Próximo.' });

  add('site-new', 'domains', 'Domínios', 'domains/NewSiteDialog', 'page', 'Novo site', 'Criar site', [
    step('Modalidade', f('mode', 'Modalidade', 'choice', { options: ['Aberto', 'Serviço', 'Template'], value: 'Aberto', hint: '«Serviço» e «Template» são outros formulários no mesmo diálogo.' })),
    step('Destino',
      f('domains', 'Domínios', 'text', { req: true, value: 'app.example.com www.app.example.com' }),
      f('upstream', 'Destino (container:porta ou URL)', 'text', { req: true, value: 'main.app.project.wnet:8080' }),
      f('file', 'Nome do ficheiro', 'text', { value: '', hint: 'Vazio = primeiro domínio; não pode existir.' }),
      f('dynamic', 'Destino é um container Docker (resolução dinâmica)', 'switch', { value: true })),
    step('HTTPS e opções',
      f('ssl', 'HTTPS', 'select', { options: ['Let\'s Encrypt (emitir agora)', 'Certificado autoassinado', 'Certificado existente', 'Sem HTTPS'], value: 'Let\'s Encrypt (emitir agora)' }),
      f('cert', 'Certificado', 'select', { options: ['app.example.com'], value: '', when: ['ssl', 'Certificado existente'] }),
      f('redirect', 'Redirecionar HTTP para HTTPS', 'switch', { value: true }),
      f('ws', 'WebSockets', 'switch', { value: true }),
      f('ipv6', 'IPv6 ([::])', 'switch', { value: false }),
      f('body', 'Tamanho máximo do corpo', 'text', { value: '20m' }),
      f('preview', 'Ficheiro gerado', 'preview', { value: 'server { ... }' })),
  ], { intro: 'Com Let\'s Encrypt publica primeiro em HTTP; se o certificado falhar o site fica só em HTTP.' });
  add('site-service', 'domains', 'Domínios', 'domains/ServicePublisher', 'page', 'Novo site a partir de um serviço', 'Publicar serviço', [
    step('Serviço',
      f('service', 'Serviço', 'picker', { req: true, options: ['loja / web (:80)'], value: '', hint: 'Containers na wnet com porta TCP; procura por stack, imagem ou porta.' }),
      f('alias', 'Alias na wnet', 'select', { options: ['loja-web'], value: 'loja-web' }),
      f('port', 'Porta', 'select', { options: ['80'], value: '80' })),
    step('Publicação',
      f('domains', 'Domínios', 'text', { req: true, value: 'loja.example.com' }),
      f('replace', 'Substituir o que já usa estes domínios', 'switch', { value: false }),
      f('name', 'Nome da publicação', 'text', { value: 'loja.example.com' }),
      f('health', 'Rota de saúde (opcional)', 'text', { value: '/api/health' }),
      f('ssl', 'HTTPS', 'choice', { options: ['Let’s Encrypt', 'Autoassinado', 'Sem HTTPS'], value: 'Let’s Encrypt' }),
      f('force', 'Redirecionar HTTP para HTTPS', 'switch', { value: true }),
      f('preview', 'Ficheiro gerado', 'preview', { value: 'server { ... }' })),
  ]);
  add('site-template', 'domains', 'Publicação', 'domains/StackTemplatePublisher', 'page', 'Publicar a partir do publish.template', 'Publicar selecionadas', [
    step('Stack', f('stack', 'Stack', 'picker', { req: true, options: ['loja'], value: 'loja', hint: 'Omitido quando a stack já está fixada.' })),
    step('Publicações declaradas',
      f('pubs', 'Publicações', 'list', { columns: ['Publicar', 'Nome', 'Domínios públicos', 'Destino', 'Container', 'SSL', 'Zonas'], value: [['sim', 'web', 'loja.example.com', 'web:80', 'loja-web', "Let's Encrypt", 'por omissão']] }),
      f('replace', 'Substituir o que já usa estes domínios', 'switch', { value: false }),
      f('conf', 'Ver configuração nginx', 'preview', { value: 'server { ... }', hint: 'Mostra também rotas, verificação de saúde e problemas.' })),
  ]);
  add('site-auto', 'resources', 'Publicação', 'domains/StackAutoPublish', 'dialog', 'Publicação automática da stack', 'Publicar a stack', [
    step('Domínio base',
      f('base', 'Domínio base da stack', 'text', { req: true, value: 'loja.example.com', hint: '«Ver serviços» antes de publicar.' }),
      f('wildcard', 'Um só certificado curinga para a stack (Bindnet)', 'switch', { value: true, hint: 'Só em servidor local.' }),
      f('services', 'Serviços encontrados', 'preview', { value: 'web.loja.example.com → loja-web:80 (publish.template) · Já publicada' }),
      f('replace', 'Substituir o que já usa estes domínios', 'switch', { value: false })),
  ]);
  ask('local-site-toggle', 'domains', 'Domínios', 'domains/LocalDomains', 'Desativar site', 'Desativar site',
    'Ativa ou desativa o site no gateway local (Bindnet).', 'loja.local.example.com', null);
  ask('publication-remove', 'domains', 'Domínios', 'domains/LocalDomains, ContainerDomains.tsx', 'Remover publicação', 'Remover publicação',
    'Remove a publicação e os seus domínios.', 'loja.example.com', 'loja.example.com');

  /* ───────── nginx ───────── */
  add('nginx-file', 'domains', 'nginx', 'domains/NginxFileDialog, NginxVisualEditor, NginxCodeEditor', 'page', 'Novo ficheiro de configuração', 'Guardar e testar', [
    step('Ficheiro',
      f('name', 'Nome do ficheiro', 'text', { req: true, value: 'app.example.com', hint: 'Só ao criar; conf.d exige .conf.' }),
      f('tab', 'Editor', 'choice', { options: ['Visual', 'Avançado'], value: 'Visual', hint: 'Snippets só Avançado.' })),
    step('Visual: bloco server (repetível)',
      f('serverName', 'Domínios (server_name)', 'text', { value: 'app.example.com', when: ['tab', 'Visual'] }),
      f('body', 'Tamanho máximo do corpo (client_max_body_size)', 'text', { value: '20m', when: ['tab', 'Visual'] }),
      f('listen', 'Portas (listen)', 'list', { columns: ['listen'], value: [['443 ssl']], when: ['tab', 'Visual'] }),
      f('cert', 'Certificado SSL', 'select', { options: ['Sem certificado', 'app.example.com'], value: 'app.example.com', when: ['tab', 'Visual'] }),
      f('acme', 'Desafios ACME', 'switch', { value: true, when: ['tab', 'Visual'] }),
      f('redirect', 'Redirecionar para HTTPS', 'switch', { value: true, when: ['tab', 'Visual'] }),
      f('headers', 'Cabeçalhos de resposta (add_header)', 'list', { columns: ['Cabeçalho e valor'], value: [['X-Frame-Options SAMEORIGIN always']], when: ['tab', 'Visual'] }),
      f('locations', 'Locations', 'list', { columns: ['Caminho', 'Destino (proxy_pass)', 'WebSockets', 'Cabeçalhos de proxy', 'Outras diretivas'], value: [['/', 'http://app:8080', 'sim', 'sim', '']], when: ['tab', 'Visual'], hint: '«Usar resolução dinâmica» por location.' }),
      f('directives', 'Outras diretivas (server e fora dos blocos)', 'env', { value: [['proxy_read_timeout', '60s']], when: ['tab', 'Visual'] })),
    step('Avançado', f('text', 'Conteúdo', 'code', { value: 'server {\n  listen 80;\n  server_name app.example.com;\n}', when: ['tab', 'Avançado'], hint: 'Mostra linha do erro de sintaxe; só leitura sem permissão.' })),
  ], { edit: true, intro: 'O nginx -t valida; se falhar, reverte. «Histórico» lista versões com Ver e Repor (Repor sem confirmação). Fechar não avisa de alterações por guardar.' });
  ask('nginx-file-delete', 'domains', 'nginx', 'pages/Domains.tsx', 'Apagar ficheiro de configuração?', 'Apagar ficheiro',
    'O ficheiro é desativado e apagado; o agente guarda cópia e repõe se o nginx -t falhar.', 'Servidor: srv-exemplo · Ficheiro: sites-available/app.example.com', 'app.example.com');
  ask('nginx-setup', 'domains', 'nginx', 'pages/Domains.tsx (NginxSetupPanel)', 'Iniciar o nginx gerido?', 'Criar e iniciar',
    'Instalação: volumes novos e portas 80/443. Migração («Migrar e ativar», escrever MIGRAR): o container antigo para por instantes, faz backup e fica para rollback.', 'Servidor: srv-exemplo · Container: kaxafirme-nginx', 'INICIAR');
  add('nginx-folder', 'domains', 'nginx', 'domains/NginxExplorer', 'dialog', 'Nova pasta', 'Criar pasta', [
    step('Nome', f('name', 'Nome', 'text', { req: true, value: 'custom', hint: 'Letras, números, @ _ . + -; não começa por ponto. «Novo ficheiro» usa o mesmo diálogo e «Criar e editar».' })),
  ]);
  add('nginx-tree-file', 'domains', 'nginx', 'domains/NginxExplorer (TreeFileDialog)', 'page', 'Editar ficheiro', 'Guardar e testar', [
    step('Ficheiro', info('path', 'Caminho', '/etc/nginx/custom/custom.conf'), f('text', 'Conteúdo', 'code', { value: '# configuração' })),
  ], { edit: true });
  ask('nginx-entry-delete', 'domains', 'nginx', 'domains/NginxExplorer', 'Apagar ficheiro?', 'Apagar ficheiro',
    'Ficheiro: guarda cópia e repõe se o nginx -t falhar. Pastas só vazias («Apagar pasta»). Protegidos nunca se apagam.', 'Caminho: custom/custom.conf', 'custom.conf');
  add('nginx-repair', 'domains', 'nginx', 'domains/RepairPanel', 'dialog', 'Diagnóstico do nginx', 'Aplicar correções', [
    step('Plano', f('auto', 'Correção automática', 'switch', { value: false, hint: 'No separador; grava de imediato.' }),
      f('plan', 'Achados', 'preview', { value: 'A corrigir: resolução dinâmica · Ação manual: certificado a expirar' })),
  ], { intro: 'Abre com «Diagnosticar e corrigir» (simulação) antes de aplicar.' });

  /* ───────── Certificados ───────── */
  add('certificate-issue', 'domains', 'Certificados', 'domains/CertificatesPanel', 'dialog', 'Emitir certificado', 'Emitir certificado', [
    step('Certificado',
      f('kind', 'Tipo', 'select', { options: ["Let's Encrypt", 'Autoassinado'], value: "Let's Encrypt" }),
      f('domains', 'Domínios', 'text', { req: true, value: 'app.example.com', hint: 'Curinga não permitido com Let\'s Encrypt.' }),
      f('key', 'Chave', 'select', { options: ['ECDSA P256', 'ECDSA P384', 'RSA 2048', 'RSA 3072', 'RSA 4096'], value: 'ECDSA P256' }),
      f('days', 'Validade (dias)', 'number', { value: 365, when: ['kind', 'Autoassinado'], hint: '1–3650' }),
      f('auto', 'Renovar automaticamente', 'switch', { value: true })),
  ]);
  add('certificate-settings', 'domains', 'Certificados', 'domains/CertificatesPanel', 'dialog', 'Definições dos certificados', 'Guardar definições', [
    step('ACME',
      f('email', 'Email da conta ACME', 'email', { value: 'ops@example.com' }),
      f('dir', 'Autoridade (diretório ACME)', 'select', { options: ["Let's Encrypt", "Let's Encrypt (staging, testes)", 'Outro (URL)'], value: "Let's Encrypt" }),
      f('url', 'URL do diretório', 'url', { value: 'https://acme.example.com/directory', when: ['dir', 'Outro (URL)'] }),
      f('ca', 'CA da autoridade (PEM, opcional)', 'textarea', { value: '', when: ['dir', 'Outro (URL)'] }),
      f('before', 'Renovar quando faltarem (dias)', 'number', { value: 30, hint: '1–60' }),
      f('ips', 'IPs públicos deste servidor', 'text', { value: '192.0.2.10' }),
      info('last', 'Última verificação de renovação', '2027-01-01 03:00')),
  ], { edit: true });
  ask('certificate-delete', 'domains', 'Certificados', 'domains/CertificatesPanel', 'Apagar certificado?', 'Apagar certificado',
    'Os ficheiros do certificado e da chave são apagados do volume ssl. Não se desfaz. Bloqueado se em uso.', null, 'app.example.com');
  ask('certificate-key-download', 'domains', 'Certificados', 'domains/CertificatesPanel', 'Descarregar a chave privada?', 'Descarregar',
    'A chave privada dá controlo total sobre o certificado. Fica registado na auditoria. (.key ou .pem)', null, null);

  /* ───────── Zonas e firewall ───────── */
  add('site-zones', 'domains', 'Zonas e firewall', 'domains/SiteZonesCell', 'dialog', 'Zonas de acesso do site', 'Aplicar zonas', [
    step('Países',
      f('quick', 'Atalhos', 'choice', { options: ['Só CPLP', 'Só PALOP', 'Só ST', 'Abrir a todos'], value: 'Só ST', hint: 'Mais até 4 grupos próprios.' }),
      f('region', 'Adicionar zona global', 'select', { options: ['CPLP (9)', 'PALOP (6)', 'UE (27)'], value: '' }),
      f('countries', 'Países permitidos', 'multi', { options: ['ST', 'PT', 'AO'], value: ['ST'], hint: 'Lista completa com pesquisa; vazio = todos.' })),
  ], { edit: true });
  add('zones', 'domains', 'Zonas e firewall', 'domains/ZonesPanel', 'page', 'Zonas de acesso', 'Aplicar zonas', [
    step('Sites e países',
      f('sites', 'Sites', 'multi', { options: ['Zona padrão (novos sites)', 'app.example.com', 'loja.example.com'], value: ['Zona padrão (novos sites)'], hint: 'Botões Todos, Ativos, Limpar seleção; pesquisa.' }),
      f('region', 'Adicionar zona global', 'select', { options: ['CPLP (9)', 'PALOP (6)', 'UE (27)'], value: '' }),
      f('countries', 'Países permitidos', 'multi', { options: ['ST', 'PT', 'AO'], value: ['ST'], hint: 'Estado parcial quando os sites diferem; «Abrir a todos».' })),
  ], { edit: true, intro: 'Outros países recebem 403.' });
  add('zone-exception', 'domains', 'Zonas e firewall', 'domains/ZonesPanel', 'dialog', 'Exceção temporária', 'Criar exceção', [
    step('Exceção',
      f('ip', 'Endereço IP ou rede', 'text', { req: true, value: '192.0.2.7' }),
      f('hours', 'Duração (horas)', 'number', { value: 24 }),
      f('reason', 'Motivo', 'text', { value: '', hint: 'Máx. 200' })),
  ], { intro: 'Hoje no fundo do diálogo de zonas; «Terminar exceção» sem confirmação.' });
  add('zone-suspend', 'domains', 'Zonas e firewall', 'domains/ZoneSuspensionDialog', 'dialog', 'Suspender filtros de zona', 'Suspender zonas', [
    step('Suspensão',
      f('scope', 'Âmbito', 'choice', { options: ['Todos os sites com zonas', 'Apenas os sites selecionados'], value: 'Todos os sites com zonas' }),
      f('sites', 'Sites', 'multi', { options: ['app.example.com'], value: [], when: ['scope', 'Apenas os sites selecionados'] }),
      f('hours', 'Duração (horas)', 'number', { value: 1 }),
      f('reason', 'Motivo', 'text', { value: '' })),
  ], { danger: false, intro: 'Com suspensão ativa há «Retomar filtros agora».' });
  add('zone-group', 'domains', 'Zonas e firewall', 'domains/ZoneGroupsDialog', 'dialog', 'Novo grupo de zonas', 'Guardar grupo', [
    step('Grupo',
      f('name', 'Nome', 'text', { req: true, value: 'Clientes Europa', hint: 'Máx. 80' }),
      f('desc', 'Descrição', 'text', { value: '', hint: 'Máx. 300' }),
      f('region', 'Adicionar zona global', 'select', { options: ['CPLP (9)', 'PALOP (6)', 'UE (27)'], value: '' }),
      f('countries', 'Países', 'multi', { req: true, options: ['PT', 'FR', 'DE'], value: ['PT', 'FR'] })),
  ], { edit: true });
  ask('zone-group-delete', 'domains', 'Zonas e firewall', 'domains/ZoneGroupsDialog', 'Apagar o grupo de zonas?', 'Apagar grupo',
    'Os sites que já o usam mantêm os seus países. Hoje é um window.confirm nativo.', null, null);
  add('firewall-ports', 'domains', 'Zonas e firewall', 'domains/PortZonesPanel', 'page', 'Zonas de acesso das portas', 'Aplicar na firewall', [
    step('Portas',
      f('ports', 'Portas', 'multi', { options: ['Zona padrão (novas portas)', 'tcp/22 SSH', 'tcp/5432'], value: ['tcp/22 SSH'], hint: 'Mostra ligações, bloqueios, Docker, «Não está à escuta»; 80/443 reservadas ao nginx.' }),
      f('adopt', 'Aplicar automaticamente às novas portas públicas (exceto SSH)', 'switch', { value: false })),
    step('Países',
      f('region', 'Adicionar zona global', 'select', { options: ['CPLP (9)', 'PALOP (6)', 'UE (27)'], value: '', hint: '«Usar zona padrão», «Abrir a todos».' }),
      f('countries', 'Países permitidos', 'multi', { options: ['ST', 'PT', 'AO'], value: ['ST', 'PT'] }),
      info('monitor', 'Monitorização da porta', 'Pacotes bloqueados, países, origens (192.0.2.90) e ligações agora.')),
    step('Aplicar',
      f('allow', 'Endereços extra permitidos (permanentes)', 'textarea', { value: '192.0.2.7', hint: 'Um IP ou rede por linha.' }),
      f('enabled', 'Zonas das portas ativas', 'switch', { value: true }),
      f('minutes', 'Prazo de confirmação das alterações SSH', 'select', { options: ['2 min', '5 min', '10 min', '15 min'], value: '5 min' }),
      f('preview', 'Pré-visualizar regras', 'preview', { value: '*filter\n:KXF-INPUT - [0:0]' }),
      info('safe', 'Segurança', 'Alterações SSH revertem sozinhas sem confirmação; há «Confirmar agora».')),
  ], { edit: true, danger: true });
  ask('firewall-remove-all', 'domains', 'Zonas e firewall', 'domains/PortZonesPanel', 'Remover todas as regras de firewall do KaxaFirme', 'Remover regras',
    'Remove cadeias KXF-* e ipsets; todas as portas ficam abertas a todos os países. As escolhas ficam guardadas.', 'Servidor: srv-exemplo', 'REMOVER');

  /* ───────── Limpeza ───────── */
  ask('cleanup-run', 'cleanup', 'Limpeza', 'pages/Cleanup.tsx', 'Executar a limpeza agora?', 'Limpar agora',
    'As ações ativas correm já (no alvo ou em tudo: containers, Docker, diretórios). Ficheiros apagados não se recuperam. «Simular» não confirma.', 'Servidor: srv-exemplo · Alvo: loja-web', null);
  add('cleanup-plan', 'cleanup', 'Limpeza', 'cleanup/PlanEditor, cleanup/ScheduleFields', 'page', 'Plano por omissão', 'Guardar plano', [
    step('Agendamento',
      f('enabled', 'Limpeza agendada', 'switch', { value: true }),
      f('time', 'Hora (do servidor)', 'time', { value: '03:30' }),
      f('days', 'Dias', 'multi', { options: ['Dom', 'Seg', 'Ter', 'Qua', 'Qui', 'Sex', 'Sáb'], value: [], hint: 'Nenhum = todos os dias.' }),
      f('parallel', 'Containers em paralelo', 'number', { value: 2, hint: '1–8' }),
      f('timeout', 'Limite por ação (min)', 'number', { value: 30, hint: '1–240' }),
      f('dry', 'As execuções agendadas só simulam', 'switch', { value: false })),
    step('Ações por tipo de container',
      f('type', 'Tipo de container', 'select', { options: ['PostgreSQL', 'MySQL / MariaDB', 'MongoDB', 'Redis', 'nginx', 'Node.js', 'Java', 'Python', 'PHP', 'MinIO', 'Genérico'], value: 'PostgreSQL' }),
      f('actions', 'Ações ativas', 'multi', { options: ['Ficheiros temporários', 'Logs da aplicação', 'Caches de pacotes', 'Log do Docker', 'VACUUM (ANALYZE)', 'ANALYZE TABLE', 'MEMORY PURGE'], value: ['Ficheiros temporários'], hint: 'Só as aplicáveis ao tipo.' }),
      f('age', 'Mais antigos que (dias)', 'number', { value: 7, hint: 'Por ação.' }),
      f('size', 'Tamanho máximo (MB)', 'number', { value: 100, hint: 'Por ação.' }),
      f('paths', 'Diretórios (um por linha)', 'textarea', { value: '/var/log/app', hint: 'Por ação.' })),
    step('Docker',
      f('dangling', 'Imagens sem etiqueta', 'switch', { value: true }),
      f('cache', 'Cache de build', 'switch', { value: true }), f('cacheDays', 'Cache de build: dias', 'number', { value: 7 }),
      f('stopped', 'Containers parados', 'switch', { value: false }), f('stoppedDays', 'Containers parados: dias', 'number', { value: 30 }),
      f('volumes', 'Volumes anónimos sem uso', 'switch', { value: false, hint: 'Ativar pede confirmação.' }),
      f('images', 'Imagens obsoletas', 'switch', { value: false, hint: 'Agentes 2.19.0+.' }), f('imageDays', 'Dias sem uso', 'number', { value: 30 }),
      f('protected', 'Imagens protegidas (nunca removidas)', 'tags', { value: ['registry.example.com/team/*', 'postgres:15'] })),
    step('Diretórios do servidor',
      f('host', 'Diretórios', 'list', { columns: ['Ativo', 'Diretório', 'Mais antigos que (dias)', 'Padrões de nome'], value: [['sim', '/var/tmp', '30', '*.gz, *.old']] })),
  ], { edit: true, intro: 'Botões: Repor predefinições, Descartar alterações, Guardar plano.' });
  ask('cleanup-volumes-enable', 'cleanup', 'Limpeza', 'cleanup/PlanEditor', 'Remover volumes anónimos sem uso?', 'Ativar remoção de volumes',
    'Os dados são apagados sem recuperação. Poupa volumes com nome e com a etiqueta io.kaxafirme.cleanup=off.', null, 'VOLUMES');
  ask('cleanup-plan-reset', 'cleanup', 'Limpeza', 'cleanup/PlanEditor', 'Repor o plano por omissão?', 'Repor plano',
    'Volta aos valores predefinidos; ajustes por serviço e container mantêm-se.', null, null);
  add('cleanup-override', 'cleanup', 'Limpeza', 'cleanup/OverrideDialog', 'page', 'Ajustar container', 'Guardar ajuste', [
    step('Geral',
      f('exclude', 'Excluir da limpeza', 'switch', { value: false }),
      f('type', 'Tipo do container', 'select', { options: ['Automático', 'PostgreSQL', 'MySQL / MariaDB', 'MongoDB', 'Redis', 'nginx', 'Node.js', 'Java', 'Python', 'PHP', 'MinIO', 'Genérico'], value: 'Automático', hint: 'Só em container.' }),
      f('own', 'Horário próprio', 'switch', { value: false }),
      f('time', 'Hora (do servidor)', 'time', { value: '03:30', when: ['own', true] }),
      f('days', 'Dias', 'multi', { options: ['Dom', 'Seg', 'Ter', 'Qua', 'Qui', 'Sex', 'Sáb'], value: [], when: ['own', true] })),
    step('Ações',
      f('actions', 'Estado de cada ação', 'list', { columns: ['Ação', 'Herdar / Ativa / Inativa', 'Dias', 'MB', 'Diretórios'], value: [['Logs da aplicação', 'Herdar', '', '', '']] }),
      f('note', 'Nota', 'text', { value: '', hint: 'Máx. 500' })),
  ], { edit: true, intro: 'Também «Ajustar serviço». Campos vazios herdam. «Remover ajuste» sem confirmação; sem permissão é «Ver».' });

  /* ───────── Serviços partilhados ───────── */
  add('shared-service', 'shared-services', 'Serviços partilhados', 'shared-services/SharedServiceDialog', 'dialog', 'Novo serviço partilhado', 'Criar serviço', [
    step('Serviço',
      f('server', 'Servidor', 'select', { req: true, options: ['srv-exemplo'], value: 'srv-exemplo', hint: 'Fixo ao editar.' }),
      f('kind', 'Tipo', 'select', { req: true, options: ['PostgreSQL', 'Redis', 'MinIO (S3)'], value: 'PostgreSQL', hint: 'Catálogo do servidor; fixo ao editar.' }),
      f('name', 'Nome', 'text', { req: true, value: 'postgres-dev', hint: 'Máx. 60' }),
      f('image', 'Imagem', 'text', { value: '', hint: 'Vazio usa a recomendada. Só ao criar.' }),
      f('memory', 'Memória máxima (MB)', 'number', { value: 1024, hint: 'Mín. 256' }),
      f('cpus', 'CPU máximo', 'number', { value: 2, hint: 'Mín. 0,25' })),
  ], { edit: true, intro: 'Alterar os limites recria o contentor (corte de alguns segundos).' });
  ask('shared-power', 'shared-services', 'Serviços partilhados', 'pages/SharedServices.tsx', 'Parar o serviço partilhado?', 'Parar serviço',
    'As stacks que o usam ficam sem o serviço. Reiniciar confirma sem texto; Iniciar não confirma.', 'Servidor: srv-exemplo', 'postgres-dev');
  ask('shared-remove', 'shared-services', 'Serviços partilhados', 'pages/SharedServices.tsx', 'Eliminar o serviço partilhado?', 'Eliminar serviço',
    'Contentor, rede e todos os dados são eliminados. Bloqueado com stacks ativas.', 'Servidor: srv-exemplo', 'postgres-dev');
  ask('shared-tenant-remove', 'shared-services', 'Serviços partilhados', 'pages/SharedServices.tsx', 'Eliminar os dados guardados?', 'Eliminar dados',
    'Os dados que a stack deixou no serviço são eliminados.', 'Servidor: srv-exemplo · Stack: loja', 'loja');
  add('stack-infra-migrate', 'stack-details', 'Serviços partilhados', 'shared-services/StackInfraPanel, InfraServicesPicker', 'page', 'Serviços de infraestrutura', 'Migrar para partilhado', [
    step('Onde corre cada serviço',
      f('services', 'Serviços', 'list', { columns: ['Serviço', 'Onde corre'], value: [['db (PostgreSQL 16)', 'Isolado, só desta stack']], hint: 'Opções: isolado, um partilhado, «Criar um novo para partilhar...». Num só sentido de cada vez.' })),
    step('Confirmar', info('stop', 'Efeito', 'A stack para enquanto os dados são copiados. «Parar e migrar»; no sentido inverso substitui o volume antigo.'), typed('loja')),
  ], { danger: true, edit: true, intro: 'Aparece na stack e no deploy de stacks (área stacks).' });

  /* ───────── Grupos ───────── */
  add('storage-group', 'storage', 'Grupos', 'ResourceGroupsPanel.tsx', 'dialog', 'Criar grupo de storage', 'Guardar grupo', [
    step('Grupo', f('name', 'Nome', 'text', { req: true, value: 'Offsite' }), f('desc', 'Descrição', 'text', { value: '' }),
      f('storages', 'Storages do grupo', 'multi', { req: true, options: ['minio-exemplo', 's3-exemplo'], value: ['minio-exemplo'] })),
  ], { edit: true });
  ask('storage-group-remove', 'storage', 'Grupos', 'ResourceGroupsPanel.tsx', 'Remover grupo de storage?', 'Remover grupo',
    'Só o grupo é removido; destinos e backups mantêm-se.', 'Servidor: srv-exemplo', 'Offsite');
  add('backup-group', 'storage', 'Grupos', 'ResourceGroupsPanel.tsx', 'page', 'Criar grupo de backup', 'Guardar grupo', [
    step('Política',
      f('name', 'Nome', 'text', { req: true, value: 'Diários' }),
      f('cron', 'Agenda cron', 'text', { value: '0 0 * * *', hint: 'Mostra a descrição legível.' }),
      f('retention', 'Retenção (dias)', 'number', { value: 7 }),
      f('compression', 'Compressão', 'select', { options: ['Sem compressão', 'Baixa', 'Média', 'Alta'], value: 'Média' }),
      f('enabled', 'Política ativa', 'switch', { value: true })),
    step('Destinos e alvos',
      f('storageGroup', 'Grupo de storage', 'select', { options: ['Selecionar storages diretamente', 'Offsite'], value: 'Selecionar storages diretamente' }),
      f('storages', 'Storages diretos', 'multi', { options: ['minio-exemplo'], value: ['minio-exemplo'], when: ['storageGroup', 'Selecionar storages diretamente'] }),
      f('stacks', 'Stacks (cria um target restaurável por stack)', 'multi', { options: ['loja'], value: [] }),
      f('targets', 'Targets existentes', 'multi', { options: ['loja-diario'], value: [] })),
  ], { edit: true, intro: 'O painel suporta «backup», mas hoje só é usado com grupos de storage. Remover um grupo de backup não pede confirmação.' });
  add('access-group', 'users', 'Grupos', 'GroupDialog.tsx', 'page', 'Novo grupo', 'Guardar grupo', [
    step('Identificação', f('name', 'Nome', 'text', { req: true, value: 'Equipa Financeira' }), f('desc', 'Descrição', 'textarea', { value: '' })),
    step('Alertas do grupo',
      f('emails', 'Emails para alertas', 'tags', { value: ['operacoes@example.com'] }),
      f('whats', 'Números WhatsApp', 'tags', { value: ['+000 00 00000'], hint: 'Com indicativo.' }),
      info('wa', 'Instância e grupo WhatsApp', 'Só ao editar: «Criar instância / mostrar QR», «Atualizar QR», «Criar / sincronizar grupo».')),
    step('Membros e privilégios', f('members', 'Membros', 'multi', { options: ['operador'], value: [] }), f('perms', 'Privilégios do grupo', 'multi', { options: ['Ver servidores', 'Gerir servidores', 'Ver stacks'], value: [] })),
    step('Recursos partilhados',
      f('servers', 'Servers', 'multi', { options: ['srv-exemplo'], value: [] }), f('stacks', 'Stacks', 'multi', { options: ['loja'], value: [] }),
      f('targets', 'Targets', 'multi', { options: ['loja-diario'], value: [] }), f('storages', 'Storages', 'multi', { options: ['minio-exemplo'], value: [] }),
      f('hub', 'Docker Hub', 'multi', { options: ['conta-exemplo'], value: [] }), f('git', 'Git', 'multi', { options: ['git-exemplo'], value: [] })),
  ], { edit: true });
})();
