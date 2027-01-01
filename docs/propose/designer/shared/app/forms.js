/* Um motor para todos os formulários (FORMS). A proposta escolhe: janela, página com resumo, ou passo a passo. */
window.FORMS ||= {};
let F = null;
/** O que ficou por acabar guarda-se: voltar a abrir o formulário retoma-o. As senhas nunca se guardam. */
const DRAFTS = {};
function stash() {
  if (!F || F.sent) return; const secret = fieldsOf(F.form).filter(f => f.type === 'password' || f.match).map(f => f.id), v = structuredClone(F.v); secret.forEach(id => { v[id] = first(fieldsOf(F.form).find(f => f.id === id)); });
  if (JSON.stringify(v) !== F.clean) { DRAFTS[F.id] = v; say(`${F.form.title}: rascunho guardado.`); } else delete DRAFTS[F.id];
}
const draftNote = () => F.draft ? `<div style="margin-bottom:16px">${note('', 'Retomou o rascunho', 'As senhas não se guardam.', btn('Começar de novo', 'fresh', { k: 's' }))}</div>` : '';
const fieldsOf = form => form.steps.flatMap(s => s.fields);
const shows = field => !field.when || [].concat(field.when[1]).some(v => String(v) === String(F.v[field.when[0]]) || Array.isArray(F.v[field.when[0]]) && F.v[field.when[0]].includes(v));
const first = field => field.value !== undefined ? structuredClone(field.value) : { switch: false, multi: [], picker: /s$/.test(field.label.split(' ')[0]) ? [] : '', tags: [], list: [], env: [] }[field.type] ?? (['select', 'choice'].includes(field.type) ? field.options?.[0] : '');
/** O objeto de onde se abriu o formulário: os textos falam dele e não de um exemplo. */
let SUBJECT = null;
const SAMPLE = { stacks: /\bloja-api\b/g, containers: /\bloja-(web|db|api-1)\b(?!:)/g, volumes: /\bloja_uploads\b/g, networks: /(?<=rede |a )backend\b/g, images: /\bloja-web:1\.4\b/g, shared: /\bpostgres-dev\b/g, sites: /\b(loja|app)\.example\.com\b/g, servers: /\bsrv-exemplo\b/g, rules: /Loja: base de dados/g, stores: /Arquivo S3/g, tokens: /integração contínua/g, users: /Rui Exemplo/g, secrets: /Base de dados de produção/g };
const PAGE_OF = { stack: ['stacks', p => stackOf(p)], container: ['containers', p => CONTAINERS.find(x => x.id === p)], volume: ['volumes', p => VOLUMES.find(x => x.id === p)], network: ['networks', p => NETWORKS.find(x => x.id === p)], image: ['images', p => IMAGES.find(x => x.id === p)], site: ['sites', p => SITES.find(x => x.id === p)], server: ['servers', p => serverOf(p)], service: ['shared', () => SHARED[0]] };
function about(form) {
  const at = SUBJECT || (r => PAGE_OF[r.name] && { id: PAGE_OF[r.name][0], row: PAGE_OF[r.name][1](r.param) })(route()); let text = JSON.stringify(form);
  const put = (find, name) => { if (name) text = text.replace(find, () => JSON.stringify(String(name)).slice(1, -1)); };
  if (at?.row) { put(SAMPLE[at.id], at.row.name); if (at.row.stack) put(SAMPLE.stacks, stackOf(at.row.stack)?.name); }
  put(SAMPLE.servers, serverOf(at?.row?.server || 'srv-lisboa')?.name || 'srv-lisboa'); return JSON.parse(text);
}
document.addEventListener('click', e => {
  if (e.target.closest('.menu, .win')) return; const line = e.target.closest('[data-row]'), map = e.target.closest('[data-stack]');
  if (line) { const live = LIVE[line.closest('[data-list]').dataset.list]; SUBJECT = { id: live.id, row: shownRows(live)[+line.dataset.row] }; } else SUBJECT = map ? { id: 'stacks', row: stackOf(map.dataset.stack) } : null;
}, true);
function startForm(id) {
  const form = FORMS[id] && about(FORMS[id]); if (!form) return say('Formulário por desenhar: ' + id);
  F = { id, form, step: 0, err: {}, adv: {}, v: Object.fromEntries(fieldsOf(form).map(f => [f.id, first(f)])), busy: 0 };
  F.clean = JSON.stringify(F.v); if (DRAFTS[id]) { Object.assign(F.v, structuredClone(DRAFTS[id])); F.draft = true; }
  const style = FRAME.form(form);
  F.style = style;
  if (style === 'window') openWin(() => formWindow(), form.layout !== 'confirm' && (fieldsOf(form).length > 5 || form.layout !== 'dialog') ? 'wide' : '');
  else go('form/' + id);
}
const opts = f => (f.options || []).map(o => typeof o === 'object' ? o.label || o.name || o.value : o);
function input(f) {
  const id = 'f-' + f.id, v = F.v[f.id], bad = F.err[f.id] ? ` aria-invalid="true" aria-describedby="${id}-e"` : '', base = `id="${id}" data-f="${f.id}"${bad}`;
  const check = (o, type) => `<label><input type="${type}" ${type === 'checkbox' ? 'class="c"' : ''} name="${id}" data-f="${f.id}" data-o="${esc(o)}"${(type === 'radio' ? v === o : [].concat(v ?? []).includes(o)) ? ' checked' : ''}><span>${esc(o)}</span></label>`;
  switch (f.type) {
    case 'select': return `<select class="f" ${base}>${opts(f).map(o => `<option${o === v ? ' selected' : ''}>${esc(o)}</option>`).join('')}</select>`;
    case 'choice': return `<div class="opts" role="radiogroup" aria-label="${esc(f.label)}">${opts(f).map(o => check(o, 'radio')).join('')}</div>`;
    case 'multi': return `<div class="opts">${opts(f).map(o => check(o, 'checkbox')).join('')}</div>`;
    case 'picker': return opts(f).length ? `<div class="pick" tabindex="-1">${opts(f).map(o => check(o, Array.isArray(v) ? 'checkbox' : 'radio')).join('')}</div>` : '<p class="soft small">Nada para escolher.</p>';
    case 'textarea': return `<textarea class="f" rows="3" ${base} placeholder="${esc(f.placeholder)}">${esc(v)}</textarea>`;
    case 'code': return `<textarea class="f code-in" spellcheck="false" ${base} placeholder="${esc(f.placeholder)}">${esc(v)}</textarea>`;
    case 'password': return `<div class="pw"><input class="f" type="password" autocomplete="new-password" ${base} value="${esc(v)}"><span class="in">${ib('Gerar uma senha forte', 'wand-sparkles', 'gen:' + f.id)}${ib('Mostrar ou ocultar', 'eye', 'peek:' + id)}</span></div>`;
    case 'file': return `<button type="button" class="drop" data-act="file:${f.id}" data-drop="${f.id}">${icon('upload')}<span>${v ? `<b>${esc(v)}</b>` : 'Largue aqui o ficheiro ou carregue para escolher'}</span></button>`;
    case 'tags': return `<div class="tagbox">${[].concat(v || []).map((t, i) => `<span class="pill">${esc(t)}<button type="button" aria-label="Retirar ${esc(t)}" data-act="untag:${f.id}:${i}">×</button></span>`).join('')}<input ${base} data-tags placeholder="Escreva e carregue em Enter"></div>`;
    case 'env': case 'list': { const cols = f.type === 'env' ? ['Variável', 'Valor'] : f.columns || ['Valor'], rows = Array.isArray(v) ? v : []; const val = (r, c, j) => Array.isArray(r) ? r[j] : typeof r === 'object' ? r[c] ?? Object.values(r)[j] : j ? '' : r; return `<div class="lines">${rows.map((r, i) => `<div class="ln">${cols.map((c, j) => `<input class="f" aria-label="${esc(c)} ${i + 1}" placeholder="${esc(c)}" data-line="${f.id}:${i}:${j}" value="${esc(val(r, c, j))}">`).join('')}${ib('Retirar a linha ' + (i + 1), 'trash-2', `unline:${f.id}:${i}`)}</div>`).join('')}<div class="flex">${btn('Juntar linha', 'line:' + f.id, { k: 's', i: 'plus' })}${f.type === 'env' ? btn('Colar .env', 'paste:' + f.id, { k: 's quiet', i: 'clipboard-paste' }) : ''}</div></div>`; }
    case 'info': return `<p class="soft">${esc(f.value)}</p>`;
    case 'preview': return code(typeof v === 'object' ? JSON.stringify(v, null, 2) : v);
    default: return `<input class="f" type="${{ number: 'number', email: 'email', date: 'date', time: 'time', url: 'url' }[f.type] || 'text'}" ${base} value="${esc(v)}" placeholder="${esc(f.placeholder)}">`;
  }
}
function fieldHtml(f) {
  const id = 'f-' + f.id, err = F.err[f.id] ? `<span class="err" id="${id}-e" role="alert">${icon('circle-alert')}${esc(F.err[f.id])}</span>` : '', hint = f.hint ? `<span class="hint">${esc(f.hint)}</span>` : '';
  if (f.type === 'switch') return `<div class="fld switch"><div><b style="font-weight:500">${esc(f.label)}</b><br>${hint}${err}</div><button type="button" class="sw" role="switch" aria-checked="${!!F.v[f.id]}" aria-label="${esc(f.label)}" id="${id}" data-act="flip:${f.id}"></button></div>`;
  const wide = ['textarea', 'code', 'choice', 'multi', 'picker', 'file', 'tags', 'env', 'list', 'info', 'preview'].includes(f.type), own = ['choice', 'multi', 'picker', 'env', 'list', 'info', 'preview', 'file'].includes(f.type);
  return `<div class="fld ${wide ? 'full' : ''}"><${own ? 'span class="lab"' : `label for="${id}"`}>${esc(f.label)}${f.req ? '' : ['info', 'preview', 'choice', 'switch'].includes(f.type) || F.form.layout === 'confirm' || String(first(f)) ? '' : ' <span class="req">· opcional</span>'}</${own ? 'span' : 'label'}>${input(f)}${hint}${err}</div>`;
}
function section(step, i, title = true) {
  const seen = step.fields.filter(shows), main = seen.filter(f => !f.adv), rare = seen.filter(f => f.adv), open = F.adv[i] || rare.some(f => F.err[f.id]) || !main.length;
  return `<section class="fsec" id="sec-${i}">${title && step.title ? `<h3>${esc(step.title)}</h3>` : ''}<div class="fields">${main.map(fieldHtml).join('')}${rare.length && main.length ? `<button type="button" class="more" aria-expanded="${!!open}" data-act="adv:${i}">${icon('chevron-right')}Mais opções (${rare.length})</button>` : ''}${open ? rare.map(fieldHtml).join('') : ''}</div></section>`;
}
const said = f => { const v = F.v[f.id]; if (f.type === 'password') return v ? 'definida' : ''; if (f.type === 'switch') return v ? 'sim' : 'não'; if (Array.isArray(v)) return v.length ? f.type === 'env' || f.type === 'list' ? plural(v.length, 'linha', 'linhas') : v.join(', ') : ''; return String(v ?? '').split('\n')[0].slice(0, 70); };
const summary = () => `<dl class="sum">${fieldsOf(F.form).filter(f => shows(f) && !['info', 'preview'].includes(f.type) && (!f.adv || said(f) && said(f) !== String(f.value ?? '')) && said(f)).slice(0, 14).map(f => `<div><dt>${esc(f.label)}</dt><dd>${esc(said(f))}</dd></div>`).join('') || '<p class="soft small">O que preencher aparece aqui.</p>'}</dl>`;
const working = () => `<div class="working" role="status"><span class="spin"></span><b>${esc(F.form.submit || 'A guardar')}…</b><div class="meter"><i style="transform:scaleX(${F.busy / 100})"></i></div><span class="soft small">Pode fechar: continua em «A decorrer».</span></div>`;
const submitBtn = () => `<button type="button" class="btn main ${F.form.danger ? 'danger' : ''}" data-act="submit">${esc(F.form.submit || 'Guardar')}</button>`;
const stepsOf = () => F.form.steps;
function formWindow() {
  const steps = stepsOf(), many = F.form.layout === 'steps' && steps.length > 1, last = F.step === steps.length - 1;
  return `<header>${tile(formIcon(), F.form.danger ? 'bad' : undefined)}<div><h1 tabindex="-1" style="font-size:1.15rem">${esc(F.form.title)}</h1>${F.form.intro ? `<p class="soft">${esc(F.form.intro)}</p>` : ''}</div>${ib('Fechar', 'x', 'close')}</header><div class="body">${F.busy ? working() : draftNote() + (many ? stepper() + section(steps[F.step], F.step, false) : steps.map((s, i) => section(s, i, steps.length > 1)).join(''))}</div>${F.busy ? '' : `<footer><span class="grow">${many ? `Passo ${F.step + 1} de ${steps.length}` : ''}</span>${many && F.step ? btn('Voltar', 'step:' + (F.step - 1)) : btn('Cancelar', 'close')}${many && !last ? btn('Continuar', 'next', { k: 'main' }) : submitBtn()}</footer>`}`;
}
const formIcon = () => F.form.danger ? 'triangle-alert' : headIcon([F.form.title, F.form.group].join(' ')) === 'info' ? 'square-pen' : headIcon([F.form.title, F.form.group].join(' '));
const stepper = () => `<ol class="stepper">${stepsOf().map((s, i) => `<li><button type="button" class="${i < F.step ? 'done' : ''}" ${i === F.step ? 'aria-current="step"' : ''} data-act="step:${i}"><span>${i + 1}</span>${esc(s.title || 'Passo ' + (i + 1))}</button></li>`).join('')}</ol>`;
/** Volta a desenhar o formulário sem perder o foco. */
function drawForm(focus) {
  const id = focus || document.activeElement?.id, mark = document.activeElement?.dataset?.o, scroll = $('.win .body')?.scrollTop;
  if (F.style === 'window') { const w = $('.win'); if (w) w.innerHTML = formWindow(); } else { const at = $('#form'); if (at) at.innerHTML = FRAME.drawForm(); }
  const body = $('.win .body'); if (body && scroll) body.scrollTop = scroll;
  (mark ? $$('[data-o]').find(el => el.dataset.o === mark) : id && document.getElementById(id))?.focus?.({ preventScroll: !focus });
}
function valid(steps) {
  F.err = {};
  for (const f of steps.flatMap(s => s.fields).filter(shows)) {
    const v = F.v[f.id], none = v === '' || v == null || v === false || Array.isArray(v) && !v.length;
    if (f.req && none) F.err[f.id] = f.type === 'switch' ? 'Confirme para continuar.' : `Falta: ${f.label.toLowerCase()}.`;
    else if (f.type === 'email' && v && !/^\S+@\S+\.\S+$/.test(v)) F.err[f.id] = 'Este endereço não parece completo.';
    else if (f.match && v !== f.match && v !== F.v[f.match]) F.err[f.id] = F.v[f.match] !== undefined ? 'As duas não são iguais.' : `Escreva exatamente «${f.match}».`;
  }
  const bad = Object.keys(F.err)[0]; if (bad) { F.step = F.form.layout === 'steps' || FRAME.oneByOne ? F.form.steps.findIndex(s => s.fields.some(f => f.id === bad)) : 0; drawForm('f-' + bad); $('#f-' + bad)?.scrollIntoView({ block: 'center' }); }
  return !bad;
}
function submitForm() {
  if (!valid(F.form.steps)) return;
  const mine = F; F.sent = true; delete DRAFTS[F.id]; const long = F.form.layout === 'steps' || F.form.long; F.busy = 8; drawForm();
  const tick = setInterval(() => {
    mine.busy += long ? 16 : 46; if (F === mine && mine.busy < 100) { const bar = $('.working .meter i'); if (bar) bar.style.transform = `scaleX(${mine.busy / 100})`; }
    if (mine.busy < 100) return;
    clearInterval(tick); const seen = F === mine; if (seen) leaveForm(); AFTER[mine.id]?.(mine.v, seen); say(`${mine.form.title}: feito.`, !mine.form.danger);
  }, 260);
}
function leaveForm() { const style = F?.style; stash(); F = null; style === 'window' ? closeWin() : back(); }
/** O que acontece depois de um formulário terminar: um segredo para copiar, ou o que ele abriu. */
const AFTER = { 'vault-unlock': () => { S.open = true; render(); }, 'stack-infra-migrate': (v, seen) => seen && startForm('stack-infra-confirm'), 'api-token': (v, seen) => seen && startForm('api-token-issued'), 'vault-confirm': () => say('Confirmado. Durante 5 minutos pode ver e copiar senhas.') };
const PASS = () => Array.from(crypto.getRandomValues(new Uint8Array(20)), n => 'abcdefghjkmnpqrstuvwxyzABCDEFGHJKMNPQRSTUVWXYZ23456789!#%+'[n % 58]).join('') + 'aA1!';
Object.assign(window.ACTS_LATER, {
  form: id => startForm(id), fresh: () => { const id = F.id, v = JSON.parse(F.clean); delete DRAFTS[id]; F.v = v; F.draft = false; drawForm(); }, submit: submitForm, next: () => { if (valid([F.form.steps[F.step]])) { F.step++; drawForm(); $('#form h2, .win h1')?.focus(); } },
  step: i => { if (+i <= F.step || valid([F.form.steps[F.step]])) { F.step = +i; drawForm(); } }, adv: i => { F.adv[i] = !F.adv[i]; drawForm(); $(`[data-act="adv:${i}"]`)?.focus(); },
  flip: id => { F.v[id] = !F.v[id]; drawForm('f-' + id); }, gen: id => { F.v[id] = PASS(); drawForm(); const at = $('#f-' + id); at.type = 'text'; at.focus(); say('Senha gerada. Guarde-a no cofre antes de sair.'); },
  peek: id => { const at = document.getElementById(id); at.type = at.type === 'password' ? 'text' : 'password'; },
  file: id => { F.v[id] = F.v[id] ? '' : 'ficheiro-de-exemplo.tar.gz'; drawForm(); }, untag: a => { const [id, i] = a.split(':'); F.v[id].splice(i, 1); drawForm('f-' + id); },
  line: id => { (F.v[id] = [].concat(F.v[id] || [])).push(['', '']); drawForm(); $$(`[data-line^="${id}:${F.v[id].length - 1}:"]`)[0]?.focus(); }, unline: a => { const [id, i] = a.split(':'); F.v[id].splice(i, 1); drawForm(); },
  paste: id => { F.v[id] = [].concat(F.v[id] || [], [['APP_URL', 'https://loja.example.com'], ['LOG_LEVEL', 'info']]); drawForm(); say('Juntei 2 variáveis coladas.'); },
});
document.addEventListener('input', e => {
  const el = e.target, id = el.dataset?.f; if (!F) return;
  if (el.dataset.line) { const [k, i, j] = el.dataset.line.split(':'), r = F.v[k][i]; if (Array.isArray(r)) r[j] = el.value; else if (r && typeof r === 'object') r[Object.keys(r)[j]] = el.value; else F.v[k][i] = el.value; }
  if (!id || el.dataset.tags !== undefined) return;
  if (el.type === 'radio') { F.v[id] = el.dataset.o; drawForm(); } else if (el.type === 'checkbox') { const at = F.v[id] = [].concat(F.v[id] || []); el.checked ? at.push(el.dataset.o) : at.splice(at.indexOf(el.dataset.o), 1); drawForm(); }
  else if (el.tagName === 'SELECT') { F.v[id] = el.value; drawForm(); } else F.v[id] = el.value;
  const sum = $('#sum'); if (sum) sum.innerHTML = summary();
});
document.addEventListener('keydown', e => {
  const el = e.target; if (!F || e.key !== 'Enter') return;
  if (el.dataset?.tags !== undefined) { e.preventDefault(); if (el.value.trim()) { (F.v[el.dataset.f] = [].concat(F.v[el.dataset.f] || [])).push(el.value.trim()); drawForm(el.id); } }
  else if (el.matches?.('input.f')) { e.preventDefault(); const go = $('[data-act=next]') || $('[data-act=submit]'); go?.click(); }
});
for (const type of ['dragover', 'dragleave', 'drop']) document.addEventListener(type, e => { const at = e.target.closest?.('[data-drop]'); if (!at || !F) return; e.preventDefault(); at.classList.toggle('over', type === 'dragover'); if (type === 'drop') { F.v[at.dataset.drop] = e.dataTransfer.files[0]?.name || ''; drawForm(); } });
