// Confirma que cada formulário e campo de hoje tem sítio na proposta. Uso: node verificar.mjs
import { readFileSync, existsSync } from 'node:fs';
process.chdir(import.meta.dirname);
const AREAS = ['infra', 'stacks', 'dados'];
const load = files => { const window = { FORMS: {} }; for (const f of files) if (existsSync(f)) new Function('window', 'var FORMS = window.FORMS;' + readFileSync(f, 'utf8'))(window); return window.FORMS; };
const flat = form => form.steps.flatMap(s => s.fields);
let bad = 0; const say = text => { bad++; console.log(text); };
const now = load([...AREAS, 'acesso'].map(a => `../shared/forms/${a}.js`)), all = Object.entries(now);
for (const [id, form] of all) {
  const ids = flat(form).map(f => f.id);
  if (!form.title || !form.submit || !form.group) say(`${id}: falta título, botão ou grupo`);
  if (new Set(ids).size !== ids.length) say(`${id}: campo repetido`);
  for (const f of flat(form)) { if (f.when && !ids.includes(f.when[0])) say(`${id}.${f.id}: condição sobre campo que não existe`); if (!f.label && f.type !== 'info') say(`${id}.${f.id}: sem nome`); }
}
const areas = process.argv[2] ? [process.argv[2]] : AREAS; let fields = 0, forms = 0;
for (const area of areas) for (const [old, form] of Object.entries(load([`hoje/${area}.js`]))) {
  forms++; const heirs = all.filter(([id, f]) => (f.was || [id]).includes(old)); if (!heirs.length) { say(`${area}: falta o formulário ${old}`); continue; }
  for (const f of flat(form)) { fields++; if (!heirs.some(([, h]) => h.gone?.[`${old}.${f.id}`] || flat(h).some(x => x.id === f.id || x.from?.includes(f.id)))) say(`${old}.${f.id} («${f.label}») sem sítio`); }
}
console.log(bad ? `${bad} problemas` : `Tudo com sítio: ${forms} formulários e ${fields} campos de hoje em ${all.length} formulários novos.`); process.exit(bad ? 1 : 0);
