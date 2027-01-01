#!/usr/bin/env python3
"""Gera icons.js com os ícones lucide que as propostas usam. Uso: python3 icons.py <services/app/node_modules/lucide-react>"""
import json, pathlib, re, sys
here, lib = pathlib.Path(__file__).parent, pathlib.Path(sys.argv[1]) / 'dist/esm/icons'
text = ''.join(p.read_text() for p in [*here.glob('shared/app/*.js'), *here.glob('shared/live/*.js'), *here.glob('shared/redesenho/*.js'), *here.glob('*/*/proposta.html')] if p.name != 'icons.js')
names = {n for n in re.findall(r"[\"'`:]([a-z0-9]+(?:-[a-z0-9]+)*)[\"'`]", text) if (lib / (n + '.js')).exists()}
out = {}
for name in sorted(names):
    src = (lib / (name + '.js')).read_text(); real = re.search(r"default } from '\./(.+?)\.js'", src)
    if real: src = (lib / (real[1] + '.js')).read_text()
    parts = re.findall(r'\[\s*"(\w+)",\s*\{(.*?)\}\s*\]', src, re.S)
    out[name] = ''.join(f'<{tag} ' + ' '.join(f'{k}="{v}"' for k, v in re.findall(r'"?([\w-]+)"?: "([^"]*)"', attrs) if k != 'key') + '/>' for tag, attrs in parts)
(here / 'shared/app/icons.js').write_text('/* Gerado por icons.py a partir do lucide (licença ISC). */\nconst ICONS = ' + json.dumps(out, indent=0) + ';\n')
print(len(out), 'ícones')
