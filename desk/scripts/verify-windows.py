#!/usr/bin/env python3
"""Auditoria dos .exe próprios para Windows contra as práticas que reduzem falsos positivos de antivírus/Defender.

Uso: verify-windows.py <pasta-dist/win32> [--strict]
Verifica, em cada executável nosso (bin/*.exe, o launcher e o Electron):
  - não está empacotado (secções UPX*, ASPack, etc.);
  - tem recurso de versão (CompanyName/FileDescription/ProductName) e manifest "asInvoker" (o Electron
    só tem o seu próprio manifest/versão, pelo que aí o recurso é apenas avisado);
  - tem assinatura Authenticode embutida (diretório de segurança do PE);
  - tem entropia global razoável (>7.2 sugere conteúdo cifrado/empacotado).
Sai com 1 se houver falhas (e, com --strict, também avisos). Só usa a biblioteca padrão.
"""
import os
import math, struct, sys
from pathlib import Path

PACKERS = (b"UPX0", b"UPX1", b"UPX!", b".aspack", b".adata", b"MPRESS", b".petite", b".themida", b".vmp0")

def sections(d):
    pe = struct.unpack_from("<I", d, 0x3C)[0]
    if d[pe:pe + 4] != b"PE\0\0":
        raise ValueError("não é um PE")
    nsec, = struct.unpack_from("<H", d, pe + 6)
    optsz, = struct.unpack_from("<H", d, pe + 20)
    opt = pe + 24
    magic, = struct.unpack_from("<H", d, opt)
    dd = opt + (112 if magic == 0x20B else 96)
    sec = opt + optsz
    names = [d[sec + i * 40: sec + i * 40 + 8].rstrip(b"\0") for i in range(nsec)]
    cert_off, cert_size = struct.unpack_from("<II", d, dd + 4 * 8)
    return names, cert_size

def entropy(d):
    if not d: return 0.0
    c = [0] * 256
    for b in d: c[b] += 1
    n = len(d)
    return -sum(x / n * math.log2(x / n) for x in c if x)

def check(path, is_electron):
    d = path.read_bytes()
    fails, warns = [], []
    names, cert_size = sections(d)
    if any(n.startswith((b"UPX", b".aspack", b".adata", b"MPRESS", b".petite", b".themida", b".vmp")) for n in names) or b"UPX!" in d:
        fails.append("empacotado (UPX/protetor): não use empacotadores")
    version = "FileDescription".encode("utf-16-le") in d and "CompanyName".encode("utf-16-le") in d
    if not version:
        (warns if is_electron else fails).append("sem recurso de versão (CompanyName/FileDescription)")
    if not is_electron and b"asInvoker" not in d:
        fails.append('manifest sem requestedExecutionLevel "asInvoker"')
    if b"requireAdministrator" in d:
        fails.append("manifest pede requireAdministrator: eleve só pontualmente (pkexec/UAC) e não no arranque")
    if cert_size == 0:
        fails.append("sem assinatura Authenticode")
    e = entropy(d)
    if e > 7.2 and not is_electron:
        warns.append(f"entropia alta ({e:.2f}): conteúdo possivelmente empacotado")
    return fails, warns

def main():
    args = [a for a in sys.argv[1:] if not a.startswith("--")]
    strict = "--strict" in sys.argv
    root = Path(args[0] if args else os.environ.get("KXF_DIST") or Path.home() / "kaxf-apps/releases/kaxafirme") / ("" if args else "desk/win32")
    files = sorted(set(root.glob("bin/*.exe")) | set(root.glob("*.exe")) | set(root.glob("desktop/*.exe")))
    files = [f for f in files if "uninst" not in f.name.lower() and not f.name.lower().startswith("elevate")]
    if not files:
        print(f"nada para auditar em {root}", file=sys.stderr); return 1
    bad = 0
    for f in files:
        fails, warns = check(f, is_electron=f.parent.name == "desktop")
        status = "FALHA" if fails else ("aviso" if warns else "ok")
        print(f"[{status:5}] {f.relative_to(root)}")
        for m in fails: print(f"         ✗ {m}")
        for m in warns: print(f"         ! {m}")
        bad += bool(fails) or (strict and bool(warns))
    print("Lembrete: com certificado próprio (autoassinado) o SmartScreen/Defender continua a avisar; use SIGN_PFX com um certificado de CA pública (OV/EV) e submeta os binários em https://www.microsoft.com/wdsi/filesubmission")
    return 1 if bad else 0

sys.exit(main())
