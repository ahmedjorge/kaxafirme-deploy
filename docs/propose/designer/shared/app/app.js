/* Estado, navegação, ações, menus, avisos e operações a decorrer. Cada proposta só traz a moldura (FRAME). */
var START = window.START || {};
const S = { path: START.path || 'login', past: [], theme: START.theme || 'dark', state: 'normal', server: 'all', env: 'all', lang: 'Português', tabs: {}, slim: false };
const SCREENS = {}, STATES = [['normal', 'Normal'], ['empty', 'Vazio'], ['loading', 'A carregar'], ['offline', 'Sem ligação'], ['error', 'Erro'], ['readonly', 'Só leitura'], ['denied', 'Sem permissão']];
/** Sete assuntos em vez de dezasseis menus. */
const AREAS = [
  ['home', 'Início', 'house', ['home']],
  ['stacks', 'Stacks', 'layers', ['stacks', 'shared']],
  ['servers', 'Servidores', 'server', ['servers', 'resources', 'cleanup']],
  ['domains', 'Domínios', 'globe', ['domains']],
  ['backups', 'Cópias', 'archive', ['backups', 'rules', 'storage']],
  ['security', 'Segurança', 'shield-check', ['security', 'vault', 'activity']],
  ['settings', 'Definições', 'settings', ['settings', 'users', 'docs']],
];
const route = (path = S.path) => { const [name, param, tab] = path.split('/'); return { name: SCREENS[name] || name === 'form' ? name : 'notfound', param: decodeURIComponent(param || ''), tab }; };
const screen = (r = route()) => SCREENS[r.name] || {};
const areaOf = name => AREAS.find(a => a[3].includes(name)) || AREAS.find(a => a[0] === SCREENS[name]?.area) || AREAS[0];
const text = (v, r) => typeof v === 'function' ? v(r) : v;
function go(path, replace) {
  if (path === S.path) return;
  if (!replace) S.past.push(S.path); S.path = path; if (!path.startsWith('form/')) { stash(); F = null; }
  closeMenu(); closeWin(); render(true); scrollTo(0, 0); $('main')?.scrollTo(0, 0); $('main h1')?.focus({ preventScroll: true });
}
const back = () => { const to = S.past.pop() || 'home'; S.path = ''; go(to, true); };
/** Separadores de um ecrã: [id, nome, desenho, contagem?]. */
const tabsOf = r => (screen(r).tabs?.(r) || []).filter(Boolean);
const tabNow = (r, tabs) => tabs.find(t => t[0] === (S.tabs[r.name + '/' + r.param])) || tabs[0];
const TABI = { sum: 'activity', stacks: 'layers', res: 'box', proc: 'cpu', access: 'key-round', vault: 'lock', log: 'scroll-text', term: 'square-terminal', stats: 'activity', data: 'archive', raw: 'braces', box: 'box', net: 'globe', conf: 'variable', sites: 'globe', certs: 'file-badge', zones: 'map-pin', nginx: 'server', all: 'archive', snaps: 'camera', back: 'archive-restore', now: 'bell', alerts: 'shield-alert', blocks: 'ban', ssh: 'square-terminal', rules: 'shield-check', mine: 'lock', who: 'scroll-text', err: 'circle-alert', users: 'user', groups: 'users', int: 'plug', env: 'folder-tree', tok: 'key-round', alert: 'bell', sys: 'settings', what: 'eraser', plan: 'calendar-clock', past: 'history', pub: 'globe' };
const tabBar = (r, tabs) => tabs.length > 1 ? `<div class="tabs" role="tablist">${tabs.map(t => `<button type="button" role="tab" id="tab-${t[0]}" aria-selected="${t === tabNow(r, tabs)}" tabindex="${t === tabNow(r, tabs) ? 0 : -1}" data-act="tab:${t[0]}">${icon(TABI[t[0]] || (t[0].startsWith('srv-') ? 'server' : 'circle'))}${esc(t[1])}${t[3] != null ? `<small class="num">${t[3]}</small>` : ''}</button>`).join('')}</div>` : '';
/** O corpo do ecrã, conforme o estado que se está a ver. */
function guarded(draw) {
  if (S.state === 'loading') return `<div class="stack" aria-busy="true" aria-label="A carregar">${[1, 2, 3].map(() => `<section class="card"><div class="in stack" style="padding-top:18px"><div class="skel" style="width:32%"></div><div class="skel"></div><div class="skel" style="width:78%"></div></div></section>`).join('')}</div>`;
  if (S.state === 'error') return `<section class="card">${empty('Não foi possível carregar', 'O KaxaFirme respondeu com um erro. O que está a correr nos servidores não foi afetado.', `<div class="flex">${btn('Tentar de novo', 'state:normal', { k: 'main', i: 'refresh-cw' })}${btn('Ver o erro', 'go:activity')}</div>`, 'circle-alert')}</section>`;
  if (S.state === 'denied') return `<section class="card">${empty('Não tem acesso a esta página', 'Peça a um administrador que lhe dê este privilégio ou o junte a um grupo.', btn('Ir para o início', 'home'), 'lock')}</section>`;
  const top = S.state === 'offline' ? note('bad', 'Sem ligação ao KaxaFirme', 'A mostrar o que se sabia há 3 minutos. A tentar de novo sozinho.', btn('Tentar agora', 'state:normal', { k: 's' })) : S.state === 'readonly' ? note('', 'Está a ver em modo de leitura', 'Pode consultar tudo. Para alterar, peça o privilégio a um administrador.') : '';
  return top ? `<div class="stack">${top}${draw()}</div>` : draw();
}
function render(enter) {
  MENUS.length = 0; document.documentElement.dataset.theme = S.theme; document.documentElement.lang = S.lang === 'English' ? 'en' : 'pt';
  const r = route(), at = screen(r); document.title = `${text(at.title, r) || F?.form.title || 'KaxaFirme'} · KaxaFirme`;
  const box = $('#app'); box.innerHTML = at.bare ? FRAME.bare(at, r) : FRAME.shell(r, at); box.classList.toggle('enter', !!enter);
  if (!$('.demo')) document.body.insertAdjacentHTML('beforeend', '<div id="demo"></div><div class="toasts" aria-live="polite"></div>');
  $('#demo').innerHTML = `<nav class="demo" aria-label="Barra da proposta">${[...(window.LETTERS || '')].map(p => `<button type="button" aria-pressed="${p === FRAME.id}" title="Proposta ${p.toUpperCase()}" data-act="proposal:${p}">${p.toUpperCase()}</button>`).join('')}<span></span>${[['login', 'Entrar'], ['home', 'Início'], ['server/srv-lisboa', 'Servidor'], ['stack/loja', 'Stack'], ['backups', 'Cópias'], ['form/stack-new', 'Formulário']].map(([p, t]) => `<button type="button" class="sc" aria-current="${S.path === p}" data-act="scene:${p}">${t}</button>`).join('')}<button type="button" data-act="index" title="Todos os ecrãs e formulários">${icon('list-tree')}<i class="w" style="font-style:normal">Todos os ecrãs</i></button><select aria-label="Estado" data-state>${STATES.map(([id, label]) => `<option value="${id}"${id === S.state ? ' selected' : ''}>${label}</option>`).join('')}</select><button type="button" data-act="theme" aria-label="Mudar de tema">${icon(S.theme === 'dark' ? 'sun' : 'moon')}</button></nav>`;
  paintOps();
}
/* ---- janelas, menus e avisos ---- */
let from = null, drawWin = null;
function openWin(draw, kind = '') {
  if (!$('.veil')) from = document.activeElement?.dataset?.act || (menuFrom?.isConnected ? menuFrom.dataset.act : null); else $('.veil').remove(); closeMenu(true); drawWin = draw;
  document.body.insertAdjacentHTML('beforeend', `<div class="veil"><div class="win ${kind}" role="dialog" aria-modal="true">${draw()}</div></div>`);
  $('#app').inert = true; ($('.win input:not([type=checkbox]):not([type=radio]), .win textarea, .win select') || $('.win h1, .win button'))?.focus();
}
function closeWin() { if (!$('.veil')) return; $('.veil').remove(); $('#app').inert = false; if (F?.style === 'window') { stash(); F = null; } if (from) $$('[data-act]').find(el => el.dataset.act === from)?.focus(); from = null; }
let menuFrom = null;
function openMenu(items, x, y, el) {
  closeMenu(); menuFrom = el;
  const id = keep(items);
  document.body.insertAdjacentHTML('beforeend', `<div class="menu" role="menu">${items.filter(Boolean).map(it => it === '-' ? '<hr>' : typeof it === 'string' ? `<p>${esc(it)}</p>` : `<button type="button" role="menuitem" class="${it[3] || ''}" data-act="${esc(it[2])}"${lock(it[2])}>${icon(it[1])}<span class="cut">${esc(it[0])}</span></button>`).join('')}</div>`);
  const m = $('.menu'), b = m.getBoundingClientRect(); m.style.left = Math.max(8, Math.min(x, innerWidth - b.width - 8)) + 'px'; m.style.top = Math.max(8, y + b.height > innerHeight - 8 ? y - b.height - 8 : y) + 'px'; $('button', m)?.focus();
}
function closeMenu(quiet) { const m = $('.menu'); if (!m) return; m.remove(); if (!quiet && menuFrom?.isConnected) menuFrom.focus(); }
function say(words, undo) {
  const box = $('.toasts'); if (!box) return; box.insertAdjacentHTML('beforeend', `<div class="toast" role="status"><span>${esc(words)}</span>${undo ? '<button type="button" data-act="undone">Anular</button>' : ''}<button type="button" aria-label="Fechar aviso" data-act="hush">${icon('x')}</button></div>`);
  const t = box.lastElementChild; setTimeout(() => t.remove(), 6000); while (box.children.length > 3) box.firstElementChild.remove();
}
/* ---- operações longas: progresso, pausa e cancelar, sem prender o resto ---- */
const OPS = [{ name: 'Cópia de loja-online', detail: 'PostgreSQL para Arquivo S3', v: 62 }, { name: 'Atualizar portal-clientes', detail: 'A descarregar imagens em srv-lisboa', v: 28 }];
const opsList = () => OPS.length ? OPS.map((o, i) => `<div class="op"><div class="flex"><b class="grow cut">${esc(o.name)}</b>${o.v >= 100 ? status('Concluída') : `<span class="num small soft" data-opn="${i}">${Math.round(o.v)} %</span>${ib(o.pause ? 'Retomar' : 'Pausar', o.pause ? 'play' : 'pause', 'pauseop:' + i)}${ib('Cancelar', 'x', 'dropop:' + i)}`}</div>${meter(o.v).replace('<i', `<i data-opm="${i}"`).replace('meter warn', 'meter').replace('meter bad', 'meter')}<div class="flex small soft"><span class="grow cut">${esc(o.pause ? 'Em pausa' : o.detail)}</span><button type="button" style="text-decoration:underline" data-act="oplog:${i}">Ver registo</button></div></div>`).join('') : `<p class="soft" style="padding:14px">Nada a decorrer.</p>`;
function paintOps() { const n = OPS.filter(o => o.v < 100).length; $$('[data-ops]').forEach(el => { el.innerHTML = n ? `<span class="spin"></span><span class="num">${n}</span><span class="lbl">a decorrer</span>` : `${icon('circle-check')}<span class="lbl">Tudo em dia</span>`; }); $$('[data-opbox]').forEach(el => el.innerHTML = opsList()); }
setInterval(() => {
  if (S.state === 'offline' || document.hidden) return; let ended = false;
  OPS.forEach((o, i) => { if (o.v >= 100 || o.pause) return; o.v = Math.min(100, o.v + 1.6); ended ||= o.v >= 100; $$(`[data-opn="${i}"]`).forEach(el => el.textContent = Math.round(o.v) + ' %'); $$(`[data-opm="${i}"]`).forEach(el => el.style.transform = `scaleX(${o.v / 100})`); if (o.v >= 100) say(o.name + ': concluído.'); });
  if (ended) paintOps();
  $$('[data-live]').forEach(el => { const base = +el.dataset.live, v = Math.max(1, Math.min(99, Math.round(base + Math.random() * 6 - 3))); el.textContent = v + ' %'; });
}, 1500);
/* ---- pesquisa geral e índice da proposta ---- */
function finds() {
  const out = []; for (const [, label, name, screens] of AREAS) for (const s of screens) if (SCREENS[s]) out.push([text(SCREENS[s].title), name, 'go:' + s, 'Página', label]);
  for (const s of SERVERS) out.push([s.name, 'server', 'go:server/' + s.id, 'Servidor']); for (const s of STACKS) out.push([s.name, 'layers', 'go:stack/' + s.id, 'Stack']); for (const d of SITES) out.push([d.name, 'globe', 'go:site/' + d.id, 'Domínio']); for (const c of CONTAINERS) out.push([c.name, 'box', 'go:container/' + c.id, 'Container']);
  for (const [id, f] of Object.entries(FORMS)) if (f.layout !== 'confirm') out.push([f.title, 'square-pen', 'form:' + id, f.group || 'Formulário']); return out;
}
function palette() {
  openWin(() => `<input type="search" id="pal" placeholder="Ir para, abrir ou fazer…" aria-label="Pesquisa geral" autocomplete="off"><ul role="listbox" id="palist"></ul>`, 'palette');
  const draw = () => { const q = $('#pal').value.toLowerCase().trim(); const hit = finds().filter(x => q ? (x[0] + ' ' + (x[4] || '')).toLowerCase().includes(q) : x[3] === 'Página' || x[3] === 'Servidor').slice(0, 14); $('#palist').innerHTML = hit.map((x, i) => `<li><button type="button" role="option" aria-selected="${!i}" data-act="${esc(x[2])}">${icon(x[1])}<span class="cut">${esc(x[0])}</span><small>${esc(x[3])}</small></button></li>`).join('') || '<li class="h">Nada encontrado.</li>'; };
  $('#pal').oninput = draw; draw();
  $('#pal').onkeydown = e => { const all = $$('#palist button'), i = all.findIndex(b => b.getAttribute('aria-selected') === 'true'); if (/Arrow(Down|Up)/.test(e.key)) { e.preventDefault(); const n = (i + (e.key === 'ArrowDown' ? 1 : -1) + all.length) % all.length; all[i]?.setAttribute('aria-selected', false); all[n]?.setAttribute('aria-selected', true); all[n]?.scrollIntoView({ block: 'nearest' }); } if (e.key === 'Enter') all[i]?.click(); };
}
function indexWin() {
  const groups = {}; for (const [id, f] of Object.entries(FORMS)) (groups[f.group || 'Outros'] ||= []).push([f.title, 'form:' + id]);
  const first = { server: 'srv-lisboa', stack: 'loja', container: 'c1', volume: 'v1', network: 'n1', image: 'i1', project: 'antigo', site: 'd1' };
  const pages = Object.entries(SCREENS).map(([id, s]) => [first[id] ? s.label || id : text(s.title), 'go:' + id + (first[id] ? '/' + first[id] : '')]);
  const part = ([title, items]) => `<section><h3>${esc(title)} <span class="count num">${items.length}</span></h3>${items.map(([t, act]) => `<button type="button" data-act="${esc(act)}">${esc(t)}</button>`).join('')}</section>`;
  openWin(() => `<header><div><h1 tabindex="-1" style="font-size:1.15rem">Todos os ecrãs e formulários</h1><p class="soft">${pages.length} páginas e ${Object.keys(FORMS).length} formulários. Carregue num para o abrir nesta proposta.</p></div>${ib('Fechar', 'x', 'close')}</header><div class="body"><div class="index">${[['Páginas', pages], ...Object.entries(groups)].map(part).join('')}</div></div>`, 'wide');
}
const ACTS = {
  go, home: () => go('home'), back, close: () => { if (F && F.style !== 'window') leaveForm(); else closeWin(); }, index: indexWin, palette, hush: (a, el) => el.closest('.toast').remove(), undone: (a, el) => { el.closest('.toast').remove(); say('Anulado.'); },
  tab: id => { const r = route(); S.tabs[r.name + '/' + r.param] = id; FRAME.tab ? FRAME.tab(id) : render(); $(`#tab-${id}`)?.focus(); }, menu: (i, el) => { const b = el.getBoundingClientRect(); openMenu(MENUS[i], b.right - 230 < 8 ? b.left : b.right - 230, b.bottom + 4, el); },
  say: a => say(a), undo: a => say(a, true), set: (a, el) => { const on = el.getAttribute('aria-checked') !== 'true'; el.setAttribute('aria-checked', on); say(`${a}: ${on ? 'ligado' : 'desligado'}.`, true); },
  run: a => { OPS.unshift({ name: a, detail: 'A começar', v: 2 }); paintOps(); say(a + ': começou. Acompanhe em «A decorrer».'); }, pauseop: i => { OPS[i].pause = !OPS[i].pause; paintOps(); }, dropop: i => { say(OPS[i].name + ': cancelado.'); OPS.splice(i, 1); paintOps(); },
  oplog: i => openWin(() => `<header><div><h1 tabindex="-1" style="font-size:1.15rem">${esc(OPS[i].name)}</h1><p class="soft">${esc(OPS[i].detail)}</p></div>${ib('Fechar', 'x', 'close')}</header><div class="body">${code('12:04:01 Ligação ao servidor: pronta\n12:04:02 Espaço livre: 182 GB\n12:04:03 A preparar os dados\n12:04:19 WARN 1 tabela maior do que 2 GB\n12:04:40 A enviar: 62 %')}</div>`, 'wide'),
  ops: (a, el) => { const b = el.getBoundingClientRect(); closeMenu(); menuFrom = el; document.body.insertAdjacentHTML('beforeend', `<div class="menu ops" role="dialog" aria-label="A decorrer" style="top:${Math.min(b.bottom + 6, innerHeight - 300)}px;left:${Math.max(8, Math.min(b.left, innerWidth - 412))}px"><p>A decorrer</p><div data-opbox>${opsList()}</div></div>`); $('.menu button')?.focus(); },
  theme: () => { S.theme = S.theme === 'dark' ? 'light' : 'dark'; document.documentElement.dataset.theme = S.theme; render(); }, state: id => { S.state = id; render(); }, server: id => { S.server = id; render(); }, env: id => { S.env = id; render(); say(id === 'all' ? 'A mostrar todos os ambientes.' : `A mostrar só ${id}.`); }, lang: id => { S.lang = id; render(); say(id === 'English' ? 'No produto, todo o texto passa a inglês.' : 'Idioma: português.'); }, slim: () => { S.slim = !S.slim; render(); },
  proposal: p => { const keepIt = { path: S.path.startsWith('form/') ? S.past.at(-1) || 'home' : S.path, theme: S.theme }; parent !== window ? parent.postMessage({ proposal: p, ...keepIt }, '*') : 0; },
  scene: p => { closeWin(); S.state = 'normal'; if (p.startsWith('form/')) { go('stacks'); startForm(p.slice(5)); } else go(p); },
  logout: () => go('login'), ...window.ACTS_LATER,
};
document.addEventListener('click', e => {
  const el = e.target.closest('[data-act]');
  if ($('.menu') && !e.target.closest('.menu')) { const same = el?.dataset.act.startsWith('menu:') && el === menuFrom; closeMenu(); if (same) return; }
  if (!el || el.disabled) { if (e.target.classList.contains('veil')) ACTS.close(); return; }
  const i = el.dataset.act.indexOf(':'), name = i < 0 ? el.dataset.act : el.dataset.act.slice(0, i), arg = i < 0 ? '' : el.dataset.act.slice(i + 1);
  if (el.closest('.menu') && !/pauseop|dropop/.test(name)) closeMenu(name !== 'say'); if (el.closest('.index, .palette')) closeWin();
  ACTS[name] ? ACTS[name](arg, el) : say('Ação por desenhar: ' + name);
});
document.addEventListener('change', e => { if (e.target.dataset?.state !== undefined) ACTS.state(e.target.value); });
document.addEventListener('keydown', e => {
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') { e.preventDefault(); return $('.palette') ? closeWin() : palette(); }
  if (e.key === 'Escape') { if ($('.menu')) closeMenu(); else if ($('.veil')) ACTS.close(); return; }
  const near = e.target.closest?.('[role=menu], [role=tablist]');
  if (near && /^Arrow/.test(e.key)) { const all = $$('button:not([disabled])', near), n = all[(all.indexOf(document.activeElement) + (/Down|Right/.test(e.key) ? 1 : -1) + all.length) % all.length]; if (n) { e.preventDefault(); near.matches('[role=tablist]') ? n.click() : n.focus(); } }
  if (e.key === 'Tab' && $('.win')) { const all = $$('.win button:not([disabled]), .win input, .win select, .win textarea').filter(x => x.offsetParent); if (!all.length) return; const end = e.shiftKey ? all[0] : all.at(-1); if (document.activeElement === end || !$('.win').contains(document.activeElement)) { e.preventDefault(); (e.shiftKey ? all.at(-1) : all[0]).focus(); } }
});
addEventListener('load', () => { if (location.hash.length > 1) S.path = location.hash.slice(1); const want = S.path.startsWith('form/') && S.path.slice(5); if (want) S.path = 'home'; render(true); if (want) startForm(want); });
