#!/usr/bin/env python3
"""Gera o compose.yml (e compose.env.example) que acompanha a release do desk no GitHub.

O compose do projeto é renderizado SEM interpolar variáveis (`docker compose config --no-interpolate
--no-path-resolution`): os `${SEGREDOS}` ficam como referências e nenhum valor do .env entra no ficheiro. Depois:
  - removem-se os blocos `build` (a release só usa imagens publicadas);
  - as variáveis das imagens (DOCKERHUB, PROJECT, STAGE, VERSION…) passam a valores literais, para o compose
    apontar para as imagens exatas publicadas no Docker Hub;
  - `--image SERVICO=IMAGEM` fixa a imagem de um serviço (usado onde o compose só tem tags locais);
  - lista-se em compose.env.example as variáveis que o utilizador tem de fornecer.

  release-compose.py compose --repo DIR --out DIR -f FICHEIRO.yml [-f ...] [--sub NOME=VALOR ...] [--image SVC=IMG ...]
  release-compose.py images  --repo DIR -f FICHEIRO.yml [-f ...] [--sub NOME=VALOR ...] [--image SVC=IMG ...]
                             imprime as imagens dos serviços com `build` (as que se publicam), uma por linha
"""
import argparse, os, re, subprocess, sys

try:
    import yaml
except ImportError:
    sys.exit("PyYAML em falta (pip install pyyaml).")

VAR = re.compile(r"\$\{([A-Za-z_][A-Za-z0-9_]*)(?:(:?[-?+])([^}]*))?\}")


def render(repo, files):
    cmd = ["docker", "compose"]
    for f in files:
        cmd += ["-f", f]
    cmd += ["config", "--no-interpolate", "--no-path-resolution"]
    out = subprocess.run(cmd, cwd=repo, check=True, capture_output=True, text=True).stdout
    return yaml.safe_load(out)


def subst(text, subs):
    """Substitui ${NOME} e ${NOME:-x} pelos valores de --sub, do ambiente ou (por último) pelo valor por omissão."""
    def one(m):
        name, op, arg = m.group(1), m.group(2), m.group(3)
        if name in subs:
            return subs[name]
        if os.environ.get(name):
            return os.environ[name]
        if op in (":-", "-") and arg is not None:
            return arg
        return m.group(0)
    return VAR.sub(one, text)


def services(doc, subs, forced):
    built = {}
    for name, svc in (doc.get("services") or {}).items():
        has_build = "build" in svc
        if has_build:
            del svc["build"]
        if name in forced:
            svc["image"] = forced[name]
        elif "image" in svc:
            svc["image"] = subst(svc["image"], subs)
        if has_build:
            built[name] = svc.get("image", "")
    return built


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("mode", choices=["compose", "images"])
    ap.add_argument("--repo", required=True)
    ap.add_argument("--out")
    ap.add_argument("-f", dest="files", action="append", required=True)
    ap.add_argument("--sub", action="append", default=[])
    ap.add_argument("--image", action="append", default=[])
    a = ap.parse_args()
    subs = dict(s.split("=", 1) for s in a.sub)
    forced = dict(s.split("=", 1) for s in a.image)
    doc = render(a.repo, a.files)
    built = services(doc, subs, forced)
    if a.mode == "images":
        for img in built.values():
            if not img or VAR.search(img):
                sys.exit("Imagem por resolver (defina --sub/--image): %r" % img)
            print(img)
        return
    doc.pop("name", None)  # o nome do projeto Compose é do operador, não do checkout que gerou o ficheiro
    os.makedirs(a.out, exist_ok=True)
    text = yaml.safe_dump(doc, sort_keys=False, default_flow_style=False, width=4096)
    header = ("# Gerado pela release (desk/scripts/release-docker.sh). Imagens fixas no Docker Hub; sem segredos.\n"
              "# Copie compose.env.example para .env e preencha as variáveis antes de `docker compose up -d`.\n")
    with open(os.path.join(a.out, "compose.yml"), "w") as fh:
        fh.write(header + text)
    required, optional = {}, {}
    for m in VAR.finditer(text):
        name, op, arg = m.group(1), m.group(2), m.group(3)
        if op in (":?", "?"):
            required[name] = arg
        elif op in (":-", "-"):
            optional.setdefault(name, arg)
        else:
            optional.setdefault(name, "")
    for n in list(optional):
        if n in required:
            del optional[n]
    lines = ["# Variáveis usadas por compose.yml. Obrigatórias primeiro; as restantes mostram o valor por omissão.\n"]
    for n in sorted(required):
        lines.append("# obrigatória: %s\n%s=\n" % (required[n] or "defina um valor", n))
    for n in sorted(optional):
        lines.append("#%s=%s\n" % (n, optional[n]))
    with open(os.path.join(a.out, "compose.env.example"), "w") as fh:
        fh.writelines(lines)
    print("compose.yml e compose.env.example em %s (%d serviços, %d imagens a publicar)" % (a.out, len(doc.get("services") or {}), len(built)))


main()
