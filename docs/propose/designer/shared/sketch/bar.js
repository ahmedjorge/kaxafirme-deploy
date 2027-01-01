/* Só a barra de ver propostas e meia dúzia de ajudas. Cada esboço tem o seu desenho. */
const $ = (q, at = document) => at.querySelector(q), $$ = (q, at = document) => [...at.querySelectorAll(q)];
const esc = s => String(s ?? '').replace(/[&<>"]/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' })[c]);
const icon = n => `<svg class="i" viewBox="0 0 24 24" aria-hidden="true">${ICONS[n] || ICONS.circle}</svg>`;
const KF = '<svg class="kfm" viewBox="40 60 175 136" aria-hidden="true"><path fill="currentColor" d="M44 64H81V110L129 64H212L192 94H142L102 135L132 165V114H201L183 144H163V192H128L100 164L72 192H44Z"/></svg>';
const calm = matchMedia('(prefers-reduced-motion: reduce)').matches, wait = ms => new Promise(r => setTimeout(r, calm ? 0 : ms));
const START = window.START || {}, ACT = {}; let scene = '', theme = START.theme || 'dark';
const PATHS = { login: 'login', home: 'home', stack: 'stack/loja', form: 'stacks' };
const sceneOf = p => !p || p === 'login' ? 'login' : p === 'home' ? 'home' : p.startsWith('stack/') ? 'stack' : p === 'stacks' || p.startsWith('form') ? 'form' : 'home';
const show = (s, arg) => { scene = s; document.documentElement.dataset.theme = theme; document.documentElement.dataset.scene = s; $('#app').innerHTML = ''; SCENES[s](arg); bar(); scrollTo(0, 0); AFTER[s]?.(arg); $('#app h1')?.focus({ preventScroll: true }); };
const AFTER = {};
const bar = () => { const at = $('#bar') || document.body.appendChild(Object.assign(document.createElement('nav'), { id: 'bar' })); at.setAttribute('aria-label', 'Ver a proposta');
  at.innerHTML = [...(window.LETTERS || '')].map(l => `<button aria-current="${l === ME}" data-to="${l}" aria-label="Proposta ${l.toUpperCase()}">${l.toUpperCase()}</button>`).join('') + (window.LETTERS ? '<i></i>' : '') + [['login', 'Entrar'], ['home', 'Início'], ['stack', 'Stack'], ['form', 'Formulário']].map(([k, t]) => `<button aria-current="${k === scene}" data-scene="${k}">${t}</button>`).join('') + `<button data-theme-b aria-label="${theme === 'dark' ? 'Tema claro' : 'Tema escuro'}">${icon(theme === 'dark' ? 'sun' : 'moon')}</button>`; };
document.addEventListener('click', e => { const b = e.target.closest('button,[data-do]'); if (!b) return; const d = b.dataset;
  if (d.to) { if (d.to !== ME) parent.postMessage({ proposal: d.to, path: PATHS[scene], theme }, '*'); } else if (d.scene) show(d.scene); else if ('themeB' in d) { theme = theme === 'dark' ? 'light' : 'dark'; document.documentElement.dataset.theme = theme; bar(); } else if (d.do) { const [n, ...a] = d.do.split(':'); ACT[n]?.(a.join(':'), b, e); } });
const begin = () => show(sceneOf(START.path || location.hash.slice(1)));
