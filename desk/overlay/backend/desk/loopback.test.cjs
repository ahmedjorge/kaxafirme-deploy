'use strict';
const test = require('node:test');
const assert = require('node:assert');
const http = require('node:http');
const net = require('node:net');
require('./loopback.cjs');

const listen = (srv, ...args) => new Promise((res) => srv.listen(...args, () => res(srv.address())));

test('listen(port, "0.0.0.0") passa a 127.0.0.1', async () => {
  const s = http.createServer(); const a = await listen(s, 0, '0.0.0.0');
  assert.strictEqual(a.address, '127.0.0.1'); s.close();
});
test('listen(port) sem host passa a 127.0.0.1', async () => {
  const s = http.createServer(); const a = await listen(s, 0);
  assert.strictEqual(a.address, '127.0.0.1'); s.close();
});
test('listen({port}) e listen({host:"::"}) passam a 127.0.0.1', async () => {
  for (const o of [{ port: 0 }, { port: 0, host: '::' }]) {
    const s = net.createServer(); const a = await new Promise((r) => s.listen(o, () => r(s.address())));
    assert.strictEqual(a.address, '127.0.0.1'); s.close();
  }
});
test('um host explícito de loopback mantém-se', async () => {
  const s = http.createServer(); const a = await listen(s, 0, '127.0.0.1');
  assert.strictEqual(a.address, '127.0.0.1'); s.close();
});
