'use strict';
// Pré-carregado com NODE_OPTIONS=--require. O backend faz `app.listen(port, '0.0.0.0')` (feito para contentores);
// no desktop tudo tem de escutar só em 127.0.0.1. Reescreve endereços "qualquer interface" (ou em falta) para loopback
// sem alterar o código do backend (submódulo). Caminhos/sockets Unix e descritores não são tocados.
const net = require('node:net');

const LOOPBACK = '127.0.0.1';
const WILDCARD = new Set(['0.0.0.0', '::', '']);
const original = net.Server.prototype.listen;

net.Server.prototype.listen = function patchedListen(...args) {
  const a0 = args[0];
  if (typeof a0 === 'number' || (typeof a0 === 'string' && /^\d+$/.test(a0))) {
    if (typeof args[1] === 'string') {
      if (WILDCARD.has(args[1])) args[1] = LOOPBACK;
    } else {
      args.splice(1, 0, LOOPBACK); // listen(port[, backlog][, cb]) → host em falta = todas as interfaces
    }
  } else if (a0 && typeof a0 === 'object' && a0.path === undefined && a0.fd === undefined && a0.handle === undefined) {
    if (a0.host === undefined || WILDCARD.has(a0.host)) args[0] = { ...a0, host: LOOPBACK };
  }
  return original.apply(this, args);
};
