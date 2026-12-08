// Esquema e persistência do setup inicial. Sem dependências de Electron (testável com node --test).
// O resultado é <KAXAFIRME_STATE>/setup.env, lido pelo launcher ao arrancar os serviços.
// Os campos derivam de .env.example / docker-compose.services.yml do kaxafirme-deploy: só entram aqui as variáveis
// que um utilizador deve decidir; os segredos (JWT_SECRET, ENCRYPTION_KEY, palavras-passe, tokens, chaves) são
// gerados pelo launcher no primeiro arranque e nunca pedidos.
const fs = require('fs');
const path = require('path');

const SETUP_VERSION = '1';
const DURATION = /^\d+[smhd]$/;

const STEPS = [
  {
    id: 'access', title: 'Acesso',
    description: 'Endereço pelo qual a aplicação é aberta e origens autorizadas.',
    fields: [
      { key: 'FRONTEND_URL', label: 'URL da aplicação', type: 'url', default: 'http://localhost:3100', required: true,
        help: 'Origem permitida (CORS) e base dos links enviados por e-mail. Em local use http://localhost:3100.' },
      { key: 'CENTRIFUGO_CLIENT_ALLOWED_ORIGINS', label: 'Origens extra do tempo real', type: 'text', default: '',
        help: 'Opcional. Origens separadas por espaço; localhost:3100 e o URL acima já estão incluídos.' },
      { key: 'CICD_PUBLIC_URL', label: 'URL público para webhooks CI/CD', type: 'url', default: '',
        help: 'Opcional. Vazio = a origem do navegador.' },
    ],
  },
  {
    id: 'session', title: 'Sessão',
    description: 'Duração dos tokens (ex.: 10m, 2h, 7d).',
    fields: [
      { key: 'JWT_EXPIRES_IN', label: 'Sessão de utilizador', type: 'duration', default: '7d', required: true },
      { key: 'CENTRIFUGO_TOKEN_EXPIRES_IN', label: 'Token de tempo real', type: 'duration', default: '10m', required: true },
      { key: 'CENTRIFUGO_TERMINAL_TOKEN_EXPIRES_IN', label: 'Token de terminal', type: 'duration', default: '2h', required: true },
    ],
  },
  {
    id: 'notify', title: 'Alertas',
    description: 'Servidor SMTP e WhatsApp para alertas de monitorização. Pode ser configurado mais tarde.',
    fields: [
      { key: 'SMTP_HOST', label: 'Servidor SMTP', type: 'text', default: '', placeholder: 'smtp.exemplo.com' },
      { key: 'SMTP_PORT', label: 'Porta', type: 'port', default: '587' },
      { key: 'SMTP_SECURE', label: 'TLS direto (porta 465)', type: 'bool', default: 'false' },
      { key: 'SMTP_USER', label: 'Utilizador', type: 'text', default: '' },
      { key: 'SMTP_PASSWORD', label: 'Palavra-passe', type: 'password', default: '' },
      { key: 'SMTP_FROM', label: 'Remetente', type: 'text', default: 'KaxaFirme <noreply@kaxafirme.local>' },
      { key: 'WHATSAPP_API_KEY', label: 'Chave da API WhatsApp', type: 'password', default: '', help: 'Opcional.' },
    ],
  },
  {
    id: 'monitoring', title: 'Monitorização',
    description: 'Monitorização de servidores e, opcionalmente, de containers Docker. O Docker não é necessário para usar o KaxaFirme Desk.',
    fields: [
      { key: 'DOCKER_ENABLED', label: 'Monitorizar containers Docker deste computador', type: 'bool', default: 'false',
        help: 'Requer o Docker instalado e acessível ao utilizador dos serviços. Em Linux ativa também o agente de backup de volumes Docker.' },
      { key: 'DOCKER_HOST', label: 'Endereço do Docker (DOCKER_HOST)', type: 'text', default: '',
        placeholder: 'unix:///var/run/docker.sock', help: 'Opcional. Vazio = predefinido do sistema (Windows: npipe:////./pipe/docker_engine).' },
      { key: 'MONITORING_ENABLED', label: 'Monitorização de servidores e stacks', type: 'bool', default: 'true' },
      { key: 'MONITORING_INTERVAL_SECONDS', label: 'Intervalo (segundos)', type: 'int', min: 5, max: 86400, default: '60', required: true },
      { key: 'MONITORING_MEMORY_ALERT_PERCENT', label: 'Alerta de memória (%)', type: 'int', min: 1, max: 100, default: '90', required: true },
      { key: 'MONITORING_DISK_ALERT_PERCENT', label: 'Alerta de disco (%)', type: 'int', min: 1, max: 100, default: '90', required: true },
    ],
  },
  {
    id: 'backup', title: 'Backups',
    description: 'Limites dos trabalhos de backup e restauro.',
    fields: [
      { key: 'BACKUP_WORKER_CONCURRENCY', label: 'Backups em simultâneo', type: 'int', min: 1, max: 32, default: '3', required: true },
      { key: 'BACKUP_RESTORE_ALLOWED_HOSTS', label: 'Anfitriões permitidos para restauro por URL', type: 'text', default: '',
        help: 'Opcional. Lista separada por vírgulas.' },
    ],
  },
];

const FIELDS = STEPS.flatMap((s) => s.fields);

function defaults(overrides = {}) {
  return { ...Object.fromEntries(FIELDS.map((f) => [f.key, f.default])), ...overrides };
}

function parseEnv(text) {
  const out = {};
  for (const raw of text.split(/\r?\n/)) {
    const line = raw.trim();
    if (!line || line.startsWith('#')) continue;
    const i = line.indexOf('=');
    if (i > 0) out[line.slice(0, i).trim()] = line.slice(i + 1).trim();
  }
  return out;
}

function envFile(stateDir) {
  return path.join(stateDir, 'setup.env');
}

function load(stateDir) {
  try { return parseEnv(fs.readFileSync(envFile(stateDir), 'utf8')); } catch { return {}; }
}

/** Configurado = setup.env existe, está marcado como completo e passa a validação atual. */
function isConfigured(stateDir) {
  const v = load(stateDir);
  return v.KAXAFIRME_SETUP_COMPLETE === '1' && Object.keys(validate({ ...defaults(), ...v })).length === 0;
}

/** Devolve { CHAVE: "mensagem" } — vazio quando válido. */
function validate(values) {
  const errors = {};
  for (const f of FIELDS) {
    const v = String(values[f.key] ?? '').trim();
    if (/[\r\n]/.test(v)) { errors[f.key] = 'Valor inválido.'; continue; }
    if (!v) { if (f.required) errors[f.key] = 'Campo obrigatório.'; continue; }
    if (f.type === 'url') {
      try { const u = new URL(v); if (!/^https?:$/.test(u.protocol)) throw 0; } catch { errors[f.key] = 'URL http(s) inválida.'; }
    } else if (f.type === 'port') {
      if (!/^\d+$/.test(v) || +v < 1 || +v > 65535) errors[f.key] = 'Porta inválida (1-65535).';
    } else if (f.type === 'int') {
      if (!/^\d+$/.test(v) || +v < (f.min ?? 0) || +v > (f.max ?? Number.MAX_SAFE_INTEGER)) errors[f.key] = `Número inteiro entre ${f.min ?? 0} e ${f.max}.`;
    } else if (f.type === 'duration') {
      if (!DURATION.test(v)) errors[f.key] = 'Use o formato 10m, 2h ou 7d.';
    } else if (f.type === 'bool') {
      if (v !== 'true' && v !== 'false') errors[f.key] = 'Valor inválido.';
    }
  }
  if (String(values.SMTP_HOST ?? '').trim() && !String(values.SMTP_PORT ?? '').trim()) {
    errors.SMTP_PORT = 'Indique a porta do servidor SMTP.';
  }
  const origins = String(values.CENTRIFUGO_CLIENT_ALLOWED_ORIGINS ?? '').trim();
  if (origins) {
    for (const o of origins.split(/\s+/)) {
      try { if (!/^https?:$/.test(new URL(o).protocol)) throw 0; } catch { errors.CENTRIFUGO_CLIENT_ALLOWED_ORIGINS = `Origem inválida: ${o}`; break; }
    }
  }
  return errors;
}

/** Grava setup.env de forma atómica (0640: o grupo do serviço lê). Lança se os valores forem inválidos. */
function save(stateDir, values) {
  const merged = { ...defaults(), ...values };
  const errors = validate(merged);
  if (Object.keys(errors).length) { const e = new Error('Configuração inválida'); e.errors = errors; throw e; }
  const lines = ['# Gerado pelo assistente de configuração do KaxaFirme Desk', `# ${new Date().toISOString()}`];
  for (const f of FIELDS) lines.push(`${f.key}=${String(merged[f.key] ?? '').trim()}`);
  lines.push(`KAXAFIRME_SETUP_VERSION=${SETUP_VERSION}`, 'KAXAFIRME_SETUP_COMPLETE=1');
  fs.mkdirSync(stateDir, { recursive: true });
  const file = envFile(stateDir);
  const tmp = `${file}.tmp`;
  fs.writeFileSync(tmp, lines.join('\n') + '\n', { mode: 0o640 });
  fs.renameSync(tmp, file);
  try { fs.chmodSync(file, 0o640); } catch { /* Windows: ACL aplicada pelo chamador */ }
  return file;
}

module.exports = { STEPS, FIELDS, defaults, validate, load, save, isConfigured, envFile };
