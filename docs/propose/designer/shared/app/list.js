/* Lista de trabalho: pesquisar, filtrar, ordenar, escolher vários, teclado, botão direito, tabela ou cartões. */
const LISTS = {}, LIVE = {};
/** Mostra a lista `id`. `where` limita as linhas (por exemplo, as de um servidor). */
function list(id, o = {}) {
  const key = o.key || id;
  LIVE[key] = { ...(LIVE[key] || { q: '', f: {}, sort: null, dir: 1, sel: new Set(), size: 10, cursor: -1, last: -1 }), id, where: o.where, bare: o.bare, title: o.title };
  LIVE[key].view ||= ['logs', 'errors', 'copies', 'procs', 'files', 'containers', 'volumes', 'images', 'networks', 'alerts', 'certs', 'keys', 'sessions', 'blocks'].includes(id) ? 'table' : 'cards';
  return `<section class="card v-${LIVE[key].view} listing" data-list="${key}">${drawList(key)}</section>`;
}
const cell = (spec, r, [key, , show]) => show ? show(r) : esc(r[key]);
const scoped = r => (S.server === 'all' || !r.server || r.server === S.server) && (S.env === 'all' || !r.env || r.env === S.env);
const allRows = live => S.state === 'empty' ? [] : LISTS[live.id].rows().filter(r => scoped(r) && (!live.where || live.where(r)));
function shownRows(live) {
  const spec = LISTS[live.id], term = live.q.trim().toLowerCase();
  const rows = allRows(live).filter(r => Object.entries(live.f).every(([k, v]) => !v || String(r[k]) === v) && (!term || Object.values(r).join(' ').toLowerCase().includes(term)));
  if (!live.sort) return rows;
  const num = v => parseFloat(String(v).replace(/\./g, '').replace(',', '.'));
  const unit = { KB: 1e3, MB: 1e6, GB: 1e9, TB: 1e12 }, size = v => num(v) * (unit[String(v).match(/[KMGT]B/)?.[0]] || 1);
  const isNum = spec.cols.find(c => c[0] === live.sort)?.[3]?.n;
  return rows.sort((a, b) => live.dir * (isNum ? (size(a[live.sort]) || 0) - (size(b[live.sort]) || 0) : String(a[live.sort] ?? '').localeCompare(String(b[live.sort] ?? ''), 'pt', { numeric: true })));
}
function listBody(key) {
  const live = LIVE[key], spec = LISTS[live.id], rows = shownRows(live), page = rows.slice(0, live.size);
  if (!rows.length) return allRows(live).length ? empty('Nada corresponde à pesquisa', 'Mude o texto ou retire os filtros.', btn('Limpar filtros', 'clear:' + key), 'search-x') : empty(spec.none?.[0] || `Ainda não há ${spec.noun}`, spec.none?.[1] || 'Quando houver, aparecem aqui.', spec.add ? btn(spec.add[0], spec.add[1], { k: 'main', i: 'plus' }) : '', spec.icon);
  const pick = (r, i) => spec.bulk ? `<input type="checkbox" class="c" aria-label="Escolher ${esc(r.name)}" data-pick="${i}"${live.sel.has(r.id) ? ' checked' : ''}>` : '';
  const name = r => `${spec.open ? `<button type="button" class="name cut" data-act="${esc(spec.open(r))}" title="${esc(r.name)}">${esc(r.name)}</button>` : `<b class="name cut" title="${esc(r.name)}">${esc(r.name)}</b>`}${spec.sub ? `<small class="cut">${spec.sub(r)}</small>` : ''}`;
  const acts = r => (spec.quick?.(r) || '') + (spec.menu ? more(spec.menu(r), 'Ações de ' + r.name) : '');
  const body = live.view === 'cards'
    ? `<div class="cards">${page.map((r, i) => { const st = spec.cols.find(c => c[0] === 'state'), rest = spec.cols.filter(c => c !== st); return `<article class="card item ${/Sem ligação|Parada|Pausada|Suspenso/.test(r.state) ? 'faint' : ''}" data-row="${i}" aria-selected="${live.sel.has(r.id)}"><div class="flex top-i">${tile(r.icon || spec.icon)}<div class="grow">${name(r)}</div>${st ? `<span class="beat ${TONES[r.state] || 'off'}" role="img" aria-label="${esc(r.state)}" title="${esc(r.state)}"></span>` : ''}</div>${st && !['ok', undefined].includes(TONES[r.state]) ? `<div>${status(r.state)}</div>` : ''}<dl>${rest.slice(0, 5).map(c => `<dt>${esc(c[1])}</dt><dd>${cell(spec, r, c)}</dd>`).join('')}</dl><div class="flex foot-i">${spec.bulk ? pick(r, i) : ''}<span class="grow"></span>${spec.quick?.(r) || ''}${spec.menu ? more(spec.menu(r), 'Ações de ' + r.name) : ''}</div></article>`; }).join('')}${spec.add && !live.q && !locked(spec.add[1].includes(':') ? spec.add[1] : '') ? `<button type="button" class="newone" data-act="${spec.add[1]}">${icon('plus')}${esc(spec.add[0])}</button>` : ''}</div>`
    : `<div class="tablebox"><table><thead><tr><th>${spec.bulk ? `<input type="checkbox" class="c" aria-label="Escolher tudo" data-pick="all"${page.every(r => live.sel.has(r.id)) ? ' checked' : ''}>` : ''}</th>${[['name', spec.head || 'Nome'], ...spec.cols].map(c => `<th class="${c[3]?.n ? 'n' : ''}" aria-sort="${live.sort === c[0] ? live.dir > 0 ? 'ascending' : 'descending' : 'none'}"><button type="button" data-act="sort:${key}:${c[0]}">${esc(c[1])}${live.sort === c[0] ? icon(live.dir > 0 ? 'arrow-up' : 'arrow-down') : ''}</button></th>`).join('')}<th><span class="sr">Ações</span></th></tr></thead><tbody>${page.map((r, i) => `<tr data-row="${i}" aria-selected="${live.sel.has(r.id)}"><td>${pick(r, i)}</td><td><div class="who">${tile(r.icon || spec.icon)}<div>${name(r)}</div></div></td>${spec.cols.map(c => `<td class="${c[3]?.n ? 'n' : ''}" data-l="${esc(c[1])}">${cell(spec, r, c)}</td>`).join('')}<td class="end"><div class="acts">${acts(r)}</div></td></tr>`).join('')}</tbody></table></div>`;
  const foot = rows.length > 10 || live.q ? `<div class="listfoot"><span class="grow num">${plural(Math.min(live.size, rows.length), 'mostrado', 'mostrados')} de ${rows.length}</span>${rows.length > live.size ? btn('Mostrar mais', 'grow:' + key, { k: 's' }) : ''}</div>` : '';
  const bulk = spec.bulk && live.sel.size ? `<div class="bulk" role="toolbar" aria-label="Ações sobre os escolhidos"><b class="num">${plural(live.sel.size, 'escolhido', 'escolhidos')}</b>${spec.bulk.map(([text, name, act]) => btn(text, act.replace('#', live.sel.size), { k: 's', i: name })).join('')}${ib('Largar a seleção', 'x', 'unpick:' + key)}</div>` : '';
  return body + foot + bulk;
}
function drawList(key) {
  const live = LIVE[key], spec = LISTS[live.id], options = k => [...new Set(allRows(live).map(r => r[k]))].filter(Boolean).sort();
  const tools = live.bare ? '' : `<div class="tools"><div class="find">${icon('search')}<input type="search" placeholder="Procurar ${esc(spec.noun)}" aria-label="Procurar ${esc(spec.noun)}" data-find="${key}" value="${esc(live.q)}"></div>${(spec.filters || []).filter(([k]) => options(k).length > 1).map(([k, label]) => `<select class="f" aria-label="${esc(label)}" data-filter="${key}:${k}"><option value="">${esc(label)}</option>${options(k).map(v => `<option${live.f[k] === v ? ' selected' : ''}>${esc(v)}</option>`).join('')}</select>`).join('')}<span class="grow"></span>${seg([['table', 'Linhas', 'rows-3'], ['cards', 'Cartões', 'layout-grid']], live.view, 'view:' + key, 'Modo de ver')}${spec.add && live.title ? btn(spec.add[0], spec.add[1], { i: 'plus' }) : ''}</div>`;
  return `${live.title ? `<header><span class="hi">${icon(spec.icon)}</span><h2>${esc(live.title)}</h2>${live.bare && spec.add ? btn(spec.add[0], spec.add[1], { k: 's', i: 'plus' }) : ''}</header>` : ''}${tools ? `<div class="toolpad">${tools}</div>` : ''}<div data-body="${key}">${listBody(key)}</div>`;
}
const redraw = key => { const at = $(`[data-body="${key}"]`); if (at) at.innerHTML = listBody(key); };
function pickRow(key, i, event) {
  const live = LIVE[key], rows = shownRows(live).slice(0, live.size);
  if (i === 'all') { const all = rows.every(r => live.sel.has(r.id)); rows.forEach(r => all ? live.sel.delete(r.id) : live.sel.add(r.id)); }
  else if (event.shiftKey && live.last >= 0) rows.slice(Math.min(i, live.last), Math.max(i, live.last) + 1).forEach(r => live.sel.add(r.id));
  else { const id = rows[i].id; live.sel.has(id) ? live.sel.delete(id) : live.sel.add(id); live.last = i; }
  redraw(key); $(`[data-list="${key}"] [data-pick="${i}"]`)?.focus();
}
document.addEventListener('input', e => { const key = e.target.dataset?.find; if (key) { LIVE[key].q = e.target.value; LIVE[key].size = 10; redraw(key); } });
document.addEventListener('change', e => { const f = e.target.dataset?.filter; if (f) { const [key, k] = f.split(':'); LIVE[key].f[k] = e.target.value; redraw(key); } });
document.addEventListener('click', e => {
  const at = e.target.closest('[data-list]'); if (!at) return;
  const key = at.dataset.list, pick = e.target.closest('[data-pick]'), line = e.target.closest('[data-row]');
  if (pick) pickRow(key, pick.dataset.pick === 'all' ? 'all' : +pick.dataset.pick, e);
  else if (line && !e.target.closest('button, a, input, select')) {
    if (e.ctrlKey || e.metaKey || e.shiftKey) { if (LISTS[LIVE[key].id].bulk) pickRow(key, +line.dataset.row, e); }
    else if (!String(getSelection())) $('.name[data-act]', line)?.click();
  }
});
document.addEventListener('contextmenu', e => {
  const line = e.target.closest('[data-row]'); if (!line) return;
  const live = LIVE[line.closest('[data-list]').dataset.list], spec = LISTS[live.id], r = shownRows(live)[+line.dataset.row];
  if (spec.menu) { e.preventDefault(); SUBJECT = { id: live.id, row: r }; openMenu(spec.menu(r), e.clientX, e.clientY, $('.name', line)); }
});
document.addEventListener('keydown', e => {
  const line = document.activeElement?.closest?.('[data-row]'); if (!line || $('.menu, .veil') || /^(INPUT|SELECT)$/.test(document.activeElement.tagName) && e.key !== 'ArrowDown' && e.key !== 'ArrowUp') return;
  const next = e.key === 'ArrowDown' ? line.nextElementSibling : e.key === 'ArrowUp' ? line.previousElementSibling : null;
  if (next) { e.preventDefault(); $('button.name, input', next)?.focus(); }
});
window.ACTS_LATER ||= {};
Object.assign(window.ACTS_LATER, {
  sort: arg => { const [key, k] = arg.split(':'), live = LIVE[key]; live.dir = live.sort === k ? -live.dir : 1; live.sort = k; redraw(key); $(`[data-act="sort:${key}:${k}"]`)?.focus(); },
  clear: key => { Object.assign(LIVE[key], { q: '', f: {} }); $(`[data-list="${key}"]`).innerHTML = drawList(key); },
  grow: key => { LIVE[key].size += 20; redraw(key); },
  unpick: key => { LIVE[key].sel.clear(); redraw(key); },
  view: arg => { const [key, view] = [arg.slice(0, arg.lastIndexOf(':')), arg.slice(arg.lastIndexOf(':') + 1)]; LIVE[key].view = view; $(`[data-list="${key}"]`).className = `card v-${view} listing`; $(`[data-list="${key}"]`).innerHTML = drawList(key); $(`[data-act="view:${arg}"]`)?.focus(); },
});
