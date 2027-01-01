#!/usr/bin/env python3
"""Prepara as propostas para se abrirem sozinhas, sem servidor nem internet.

Uso: python3 docs/propose/designer/join.py <ecrã> [letra…]

Cada proposta fica com o seu index.html, que traz tudo lá dentro e não volta a mudar: só se refaz quando se dá a letra.
Depois junta as do ecrã num só index.html, com o seletor de letras, e atualiza o índice no README.md.
"""
import json
import pathlib
import re
import sys

home = pathlib.Path(__file__).resolve().parent


def record(folder):
    """O cabeçalho da ficha: «chave: valor», entre duas linhas «---»."""
    head = (folder / 'ficha.md').read_text().split('---\n')[1]
    return dict(line.split(': ', 1) for line in head.splitlines() if ': ' in line)


def proposals(screen):
    """As propostas de um ecrã, por letra."""
    found = [(record(card.parent), card.parent) for card in screen.glob('*/ficha.md')]
    return sorted(found, key=lambda pair: pair[0]['letra'])


def whole(page):
    """A página com os estilos e os scripts lá dentro."""
    text, folder = page.read_text(), page.parent
    text = re.sub(r'<link rel="stylesheet" href="([^"]+)">', lambda m: f'<style>{(folder / m[1]).read_text()}</style>', text)
    return re.sub(r'<script src="([^"]+)"></script>', lambda m: f'<script>{(folder / m[1]).read_text()}</script>', text)


def join(screen, again):
    """Congela as que faltam e junta todas numa página."""
    pages, found = {}, proposals(screen)
    letters = ''.join(card['letra'] for card, _ in found).lower()
    for card, folder in found:
        alone = folder / 'index.html'
        if not alone.exists() or card['letra'] in again:
            alone.write_text(whole(folder / 'proposta.html'))
        pages[card['letra'].lower()] = alone.read_text().replace('<head>', f'<head><script>window.LETTERS = "{letters}"</script>', 1)
    # «</» e «<!--» dentro de um script acabariam com ele.
    data = json.dumps(pages, ensure_ascii=False).replace('</', '<\\/').replace('<!--', '<\\!--')
    waiting = [card['letra'].lower() for card, _ in found if card['estado'] == 'à espera de decisão']
    first = waiting[0] if waiting else list(pages)[-1]
    (screen / 'index.html').write_text(f'''<!doctype html>
<html lang="pt">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Propostas · {found[0][0]['ecrã']}</title>
<!-- Gerado por docs/propose/designer/join.py: não editar à mão. -->
<style>html, body {{ margin: 0; height: 100%; background: #07090f; }} iframe {{ display: block; width: 100%; height: 100%; border: 0; }}</style></head>
<body><iframe title="Proposta"></iframe>
<script>
const PAGES = {data};
// Ao trocar de proposta, o ecrã e o tema ficam.
const show = (one, start = {{}}) => {{ if (!PAGES[one]) return; document.querySelector('iframe').srcdoc = PAGES[one].replace('<head>', () => '<head><script>window.START = ' + JSON.stringify({{ path: start.path, theme: start.theme }}).replace(/</g, '') + '<\\/script>'); history.replaceState(null, '', '#' + one); }};
addEventListener('message', event => show(event.data.proposal, event.data));
addEventListener('hashchange', () => show(location.hash[1]));
show(PAGES[location.hash[1]] ? location.hash[1] : '{first}');
</script></body></html>
''')


def index():
    """A tabela do README.md, feita a partir das fichas."""
    rows = ['| Ecrã | Proposta | Data e hora | O que é | Baseada em | Estado |', '|---|---|---|---|---|---|']
    for screen in sorted(path for path in home.iterdir() if path.is_dir() and proposals(path)):
        for card, folder in proposals(screen):
            letter, at = card['letra'], f'{screen.name}/{folder.name}'
            rows.append(f"| [{card['ecrã']}]({screen.name}/README.md) | [{letter}]({screen.name}/index.html#{letter.lower()}) · [ficha]({at}/ficha.md) | {card['data']} | {card['nome']} | {card['base']} | {card['estado']} |")
    page = home / 'README.md'
    start, end = '<!-- propostas -->\n', '<!-- fim -->'
    text = page.read_text()
    page.write_text(text[:text.index(start) + len(start)] + '\n'.join(rows) + '\n' + text[text.index(end):])


if __name__ == '__main__':
    join(home / pathlib.Path(sys.argv[1]).name, {letter.upper() for letter in sys.argv[2:]})
    index()
