#!/usr/bin/env python3
"""Começa uma proposta nova a partir de outra, sem mexer na outra.

Uso: python3 docs/propose/designer/new.py <ecrã> <letra de base> "<nome>" "<propósito>"
"""
import datetime
import pathlib
import re
import sys
import unicodedata

from join import home, proposals

screen = home / pathlib.Path(sys.argv[1]).name
base, name, purpose = sys.argv[2].upper(), sys.argv[3], sys.argv[4]
found = proposals(screen)
card, source = next(pair for pair in found if pair[0]['letra'] == base)
letter = chr(ord(found[-1][0]['letra']) + 1)
now = datetime.datetime.now()
plain = unicodedata.normalize('NFKD', name).encode('ascii', 'ignore').decode().lower()
short = '-'.join(re.findall(r'[a-z0-9]+', plain)[:6])
folder = screen / f'{now:%Y-%m-%d-%H%M}-{letter.lower()}-{short}'
folder.mkdir()
page = (source / 'proposta.html').read_text()
(folder / 'proposta.html').write_text(re.sub(r'<title>.*?</title>', lambda _: f'<title>Proposta {letter} · {name}</title>', page, count=1))
(folder / 'ficha.md').write_text(f'''---
ecrã: {card['ecrã']}
letra: {letter}
nome: {name}
data: {now:%Y-%m-%d %H:%M}
base: {base}
estado: em desenho
---
# Proposta {letter} · {name}

## Propósito

{purpose}

## O que muda em relação à {base}

- (por escrever)

## O que ainda não existe no código

- (por escrever)

## Decisão

Por apresentar.
''')
print(folder.relative_to(home))
