const test = require('node:test');
const assert = require('node:assert');
const fs = require('fs');
const os = require('os');
const path = require('path');
const setup = require('../src/setup');

const tmp = () => fs.mkdtempSync(path.join(os.tmpdir(), 'kfd-setup-'));

test('defaults são válidos', () => assert.deepStrictEqual(setup.validate(setup.defaults()), {}));

test('nenhum campo do assistente é um segredo gerado automaticamente', () => {
  const generated = ['JWT_SECRET', 'ENCRYPTION_KEY', 'POSTGRES_PASSWORD', 'REDIS_PASSWORD', 'BACKUP_AGENT_TOKEN',
    'MINIO_ACCESS_KEY', 'MINIO_SECRET_KEY', 'CENTRIFUGO_API_KEY', 'CENTRIFUGO_TOKEN_HMAC_SECRET'];
  for (const f of setup.FIELDS) assert.ok(!generated.includes(f.key), `${f.key} é gerado automaticamente`);
  const keys = setup.FIELDS.map((f) => f.key);
  assert.strictEqual(new Set(keys).size, keys.length, 'chaves duplicadas');
});

test('rejeita URL, porta, duração e inteiros inválidos', () => {
  const e = setup.validate({ ...setup.defaults(), FRONTEND_URL: 'ftp://x', SMTP_HOST: 'h', SMTP_PORT: '99999',
    JWT_EXPIRES_IN: 'abc', MONITORING_DISK_ALERT_PERCENT: '500' });
  assert.deepStrictEqual(Object.keys(e).sort(), ['FRONTEND_URL', 'JWT_EXPIRES_IN', 'MONITORING_DISK_ALERT_PERCENT', 'SMTP_PORT']);
});

test('valida origens extra do tempo real', () => {
  assert.ok(setup.validate({ ...setup.defaults(), CENTRIFUGO_CLIENT_ALLOWED_ORIGINS: 'http://a.com nope' }).CENTRIFUGO_CLIENT_ALLOWED_ORIGINS);
  assert.deepStrictEqual(setup.validate({ ...setup.defaults(), CENTRIFUGO_CLIENT_ALLOWED_ORIGINS: 'https://a.com http://b:8080' }), {});
});

test('rejeita quebras de linha (injeção de variáveis)', () => {
  assert.ok(setup.validate({ ...setup.defaults(), SMTP_FROM: 'a\nB=1' }).SMTP_FROM);
});

test('save/isConfigured/load fazem round-trip', () => {
  const d = tmp();
  assert.strictEqual(setup.isConfigured(d), false);
  setup.save(d, { SMTP_HOST: 'smtp.x.com', SMTP_PASSWORD: 'p=ss', DOCKER_ENABLED: 'true' });
  assert.strictEqual(setup.isConfigured(d), true);
  assert.strictEqual(setup.load(d).SMTP_PASSWORD, 'p=ss');
  assert.strictEqual(setup.load(d).DOCKER_ENABLED, 'true');
});

test('save recusa valores inválidos', () => {
  assert.throws(() => setup.save(tmp(), { FRONTEND_URL: 'x' }), /inválida/);
});

test('setup incompleto (sem marca) não conta como configurado', () => {
  const d = tmp();
  fs.writeFileSync(path.join(d, 'setup.env'), 'FRONTEND_URL=http://localhost:3190\n');
  assert.strictEqual(setup.isConfigured(d), false);
});
