'use strict';
// Migração da base de dados do KaxaFirme Desk (substitui o bin/entrypoint.sh do contentor, que depende de sh/psql).
//  1. cria a base de dados se não existir;
//  2. base vazia  -> `prisma db push` + regista todas as migrações como aplicadas (igual ao entrypoint.sh);
//  3. base com histórico -> `prisma migrate deploy`; se P3005 (sem histórico) faz baseline da primeira migração.
// Não reproduz as reconciliações manuais de migrações históricas falhadas do entrypoint.sh (só relevantes para
// instalações Docker antigas): se uma migração estiver falhada, a migração aborta e o arranque falha de forma visível.
const { spawnSync } = require('node:child_process');
const fs = require('node:fs');
const path = require('node:path');
const { Client } = require('pg');

const root = path.resolve(__dirname, '..');
const prismaCli = path.join(root, 'node_modules', 'prisma', 'build', 'index.js');
const migrationsDir = path.join(root, 'prisma', 'migrations');
const log = (m) => console.log(`[migrate] ${m}`);

function prisma(args, { capture = false } = {}) {
  const r = spawnSync(process.execPath, [prismaCli, ...args], {
    cwd: root, env: process.env, encoding: 'utf8', stdio: capture ? 'pipe' : ['ignore', 'inherit', 'inherit'],
  });
  return { status: r.status, out: `${r.stdout || ''}${r.stderr || ''}` };
}

async function withClient(url, fn) {
  const c = new Client({ connectionString: url });
  await c.connect();
  try { return await fn(c); } finally { await c.end().catch(() => {}); }
}

function adminUrl(raw, dbName) {
  const u = new URL(raw);
  u.pathname = '/postgres';
  u.search = '';
  return { admin: u.toString(), dbName };
}

async function ensureDatabase(raw) {
  const dbName = decodeURIComponent(new URL(raw).pathname.replace(/^\//, ''));
  if (!dbName) throw new Error('DATABASE_URL sem nome de base de dados');
  const { admin } = adminUrl(raw, dbName);
  await withClient(admin, async (c) => {
    const r = await c.query('SELECT 1 FROM pg_database WHERE datname = $1', [dbName]);
    if (r.rowCount === 0) {
      log(`a criar a base de dados ${dbName}`);
      await c.query(`CREATE DATABASE "${dbName.replace(/"/g, '""')}"`);
    }
  });
}

async function inspectDb(raw) {
  return withClient(raw, async (c) => {
    const tables = await c.query(
      "SELECT table_name FROM information_schema.tables WHERE table_schema = current_schema() AND table_type = 'BASE TABLE'");
    const names = tables.rows.map((r) => r.table_name);
    const hasHistory = names.includes('_prisma_migrations');
    const appTables = names.filter((n) => n !== '_prisma_migrations').length;
    let finished = 0; let failed = [];
    if (hasHistory) {
      finished = Number((await c.query('SELECT COUNT(*)::int AS n FROM "_prisma_migrations" WHERE finished_at IS NOT NULL')).rows[0].n);
      failed = (await c.query('SELECT migration_name FROM "_prisma_migrations" WHERE finished_at IS NULL AND rolled_back_at IS NULL ORDER BY started_at')).rows.map((r) => r.migration_name);
    }
    return { appTables, finished, failed };
  });
}

const migrationNames = () => (fs.existsSync(migrationsDir)
  ? fs.readdirSync(migrationsDir, { withFileTypes: true }).filter((d) => d.isDirectory()).map((d) => d.name).sort()
  : []);

function must(r, what) {
  if (r.status !== 0) { console.error(r.out); throw new Error(`${what} falhou (código ${r.status})`); }
}

async function main() {
  const url = process.env.DATABASE_URL;
  if (!url) throw new Error('DATABASE_URL em falta');
  if (process.env.RUN_DB_MIGRATE === 'false') { log('RUN_DB_MIGRATE=false: nada a fazer'); return; }
  await ensureDatabase(url);
  const st = await inspectDb(url);

  if (st.appTables === 0 && st.finished === 0) {
    log('base vazia: a inicializar a partir do schema Prisma');
    for (const name of st.failed) must(prisma(['migrate', 'resolve', '--rolled-back', name]), `resolve --rolled-back ${name}`);
    must(prisma(['db', 'push', '--skip-generate']), 'prisma db push');
    for (const name of migrationNames()) {
      log(`a registar '${name}' como aplicada`);
      must(prisma(['migrate', 'resolve', '--applied', name]), `resolve --applied ${name}`);
    }
  } else {
    if (st.failed.length) throw new Error(`migrações falhadas no histórico (${st.failed.join(', ')}); resolva-as manualmente com prisma migrate resolve`);
    let r = prisma(['migrate', 'deploy'], { capture: true });
    if (r.status !== 0 && /P3005/.test(r.out)) {
      const base = migrationNames()[0];
      if (!base) { console.error(r.out); throw new Error('base existente sem histórico e sem migrações para baseline'); }
      log(`base existente sem histórico: baseline de '${base}'`);
      must(prisma(['migrate', 'resolve', '--applied', base]), 'baseline');
      r = prisma(['migrate', 'deploy'], { capture: true });
    }
    process.stdout.write(r.out);
    must(r, 'prisma migrate deploy');
  }
  if (process.env.RUN_DB_PUSH === 'true') must(prisma(['db', 'push']), 'prisma db push');
  log('base de dados pronta');
}

main().catch((e) => { console.error(`[migrate] ${e.message}`); process.exit(1); });
