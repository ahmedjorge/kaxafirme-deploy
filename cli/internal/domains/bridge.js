// Runs inside the backend container of the local KaxaFirme (KXF), started by `kxf domains`.
// Access to its Docker is administrative access to the installation: a short-lived token, limited to these
// permissions and routes, uses the normal authenticated and audited API and is revoked when the command ends.
// One JSON request per line on stdin, one JSON answer per line on stdout.
const { PrismaClient } = require('@prisma/client');
const { randomBytes, createHash } = require('node:crypto');
const { createInterface } = require('node:readline');
const ID = '[A-Za-z0-9_.-]+';
const ROUTES = [
  ['GET', '/servers'], ['GET', '/stacks'], ['POST', '/stacks'],
  ['GET', `/resources/containers/${ID}/${ID}/publication-target`],
  ['GET', `/domain-publications/${ID}`], ['POST', `/domain-publications/${ID}/${ID}`], ['DELETE', `/domain-publications/${ID}`],
  ['GET', `/domain-publications/${ID}/stack/${ID}/template`],
  ['POST', `/domain-publications/${ID}/stack/${ID}/auto-publish(?:/preview)?`],
].map(([method, path]) => [method, new RegExp(`^/api${path}$`)]);
const LIFE = 15 * 60000;
(async () => {
  const db = new PrismaClient();
  let token = '', id = '', until = 0;
  const revoke = async () => { if (id) await db.apiToken.update({ where: { id }, data: { revokedAt: new Date() } }); id = ''; };
  const authorize = async () => {
    if (Date.now() < until) return;
    await revoke();
    const user = await db.user.findFirst({ where: { role: 'ADMIN', status: 'ACTIVE' }, orderBy: { createdAt: 'asc' }, select: { id: true } });
    if (!user) throw Error('administrator');
    token = 'kxf_' + randomBytes(32).toString('base64url');
    const record = await db.apiToken.create({ data: { userId: user.id, name: 'kxf domains (local)', prefix: token.slice(0, 11), tokenHash: createHash('sha256').update(token).digest('hex'), permissions: ['servers.manage', 'stacks.manage'], expiresAt: new Date(Date.now() + LIFE) }, select: { id: true } });
    id = record.id;
    until = Date.now() + LIFE - 120000;
  };
  try {
    for await (const line of createInterface({ input: process.stdin })) {
      const r = JSON.parse(line);
      let answer;
      try {
        if (!ROUTES.some(([method, path]) => method === r.method && path.test(r.path)) || /\/\.{1,2}(?:\/|$)/.test(r.path)) throw Error('route');
        await authorize();
        const response = await fetch('http://127.0.0.1:' + Number(process.env.PORT || 3150) + r.path, {
          method: r.method, redirect: 'error', signal: AbortSignal.timeout(90000),
          headers: { authorization: 'Bearer ' + token, 'content-type': 'application/json', 'user-agent': 'kxf-domains/local' },
          body: r.body ? JSON.stringify(r.body) : undefined,
        });
        const text = await response.text();
        answer = { status: response.status, body: text ? JSON.parse(text) : null };
      } catch (error) {
        // Never the original error: it can carry the database address.
        answer = { status: 0, failure: ['administrator', 'route'].includes(error?.message) ? error.message : error?.name === 'TimeoutError' ? 'timeout' : 'request' };
      }
      process.stdout.write(JSON.stringify(answer) + '\n');
    }
  } finally {
    try { await revoke(); } finally { await db.$disconnect(); }
  }
})().catch(() => { process.exitCode = 1; });
