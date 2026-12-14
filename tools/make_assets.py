#!/usr/bin/env python3
"""Gera assets/demo.gif e assets/print.png (820x460) a partir da saída real
da demo do ARA 467: estação de telégrafo, fita perfurada com os campos da
versão nova e o formulário com os achados. Requer Pillow."""
import json
import subprocess
import sys
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

RAIZ = Path(__file__).resolve().parent.parent
W, H = 820, 460

MADEIRA = (74, 56, 38)
MADEIRA_ESCURA = (46, 33, 20)
PAPEL = (247, 239, 219)
PAPEL_SOMBRA = (231, 217, 184)
TINTA = (58, 44, 28)
LATAO = (201, 162, 39)
LATAO_ESCURO = (138, 109, 31)
VERMELHO = (142, 47, 34)
VERDE = (93, 107, 79)


def fonte(tamanho, negrito=False):
    nomes = [
        "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf" if negrito
        else "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf",
        "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if negrito
        else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
    ]
    for nome in nomes:
        try:
            return ImageFont.truetype(nome, tamanho)
        except OSError:
            continue
    return ImageFont.load_default()


def dados_demo():
    saida = subprocess.run(
        [str(RAIZ / "bin" / "ara467"), "scan", "--antes", str(RAIZ / "exemplo" / "antes"),
         "--depois", str(RAIZ / "exemplo" / "depois"), "--json"],
        capture_output=True, text=True, check=True, cwd=RAIZ)
    return json.loads(saida.stdout)


def cena(rel, avanco, pressionado):
    img = Image.new("RGB", (W, H), MADEIRA)
    d = ImageDraw.Draw(img)
    for x in range(0, W, 122):  # tábuas da mesa
        d.line([(x, 0), (x, H)], fill=(60, 44, 28), width=3)
    # placa da estação
    d.rectangle([28, 20, 420, 86], fill=MADEIRA_ESCURA, outline=(169, 143, 95), width=3)
    d.text((46, 30), "ARA 467 · Protocolo", font=fonte(27, True), fill=(232, 217, 176))
    d.text((46, 60), "Campo numerado, contrato respeitado.", font=fonte(15), fill=(203, 180, 131))
    # carimbo
    d.rectangle([566, 30, 792, 66], outline=(229, 160, 143), width=2)
    d.text((584, 40), "CONTRATO ROMPIDO", font=fonte(15, True), fill=(229, 160, 143))
    # janela da fita
    d.rectangle([28, 104, 792, 206], fill=(36, 26, 15), outline=MADEIRA_ESCURA, width=2)
    d.rectangle([28, 118, 792, 192], fill=PAPEL)
    campos = rel["campos"]
    quebrados = {a["alvo"].rsplit(".", 1)[-1] for a in rel["achados"]}
    x0 = 52 - avanco
    for campo in campos:
        cx = x0 + 30
        cor = VERMELHO if campo["nome"] in quebrados else TINTA
        d.ellipse([cx - 17, 130, cx + 17, 164], fill=cor)
        numero = str(campo["numero"])
        d.text((cx - d.textlength(numero, font=fonte(15, True)) / 2, 138), numero,
               font=fonte(15, True), fill=PAPEL)
        nome = campo["nome"]
        d.text((cx - d.textlength(nome, font=fonte(10)) / 2, 170), nome, font=fonte(10), fill=(107, 87, 60))
        x0 += 68
    # bobina
    d.ellipse([668, 214, 762, 308], fill=PAPEL, outline=(169, 143, 95), width=4)
    d.ellipse([686, 232, 744, 290], outline=PAPEL_SOMBRA, width=3)
    d.ellipse([706, 252, 724, 270], fill=LATAO_ESCURO)
    d.text((678, 314), "bobina", font=fonte(13), fill=(232, 217, 176))
    # manipulador Morse
    base_y = 330
    d.rectangle([60, base_y, 360, base_y + 18], fill=(58, 42, 24))
    inclinacao = 10 if pressionado else 0
    d.line([(96, base_y - 26), (300, base_y - 44 + inclinacao)], fill=LATAO, width=10)
    d.ellipse([282, base_y - 66 + inclinacao, 338, base_y - 34 + inclinacao], fill=(23, 16, 10))
    d.ellipse([82, base_y - 40, 110, base_y - 12], fill=LATAO_ESCURO)
    d.rectangle([318, base_y - 24, 340, base_y], fill=LATAO_ESCURO)
    d.ellipse([318, base_y - 36, 340, base_y - 14], fill=LATAO)
    d.text((96, base_y + 26), "manipulador", font=fonte(13), fill=(232, 217, 176))
    # formulário de telegrama com achados
    fx, fy = 384, 222
    d.rectangle([fx, fy, 652, 432], fill=PAPEL, outline=(201, 180, 138), width=2)
    for y in range(fy + 34, 432, 26):
        d.line([(fx, y), (652, y)], fill=PAPEL_SOMBRA, width=1)
    d.text((fx + 14, fy + 8), "TELEGRAMA", font=fonte(15, True), fill=(169, 143, 95))
    d.text((fx + 130, fy + 9), f"nota {rel['nota']}/100", font=fonte(14, True), fill=VERMELHO)
    y = fy + 40
    for achado in rel["achados"][:6]:
        cor = VERMELHO if achado["severidade"] in ("critico", "alto") else (
            (192, 138, 30) if achado["severidade"] == "medio" else VERDE)
        d.rectangle([fx + 12, y, fx + 86, y + 18], outline=cor, width=2)
        d.text((fx + 17, y + 3), achado["severidade"].upper(), font=fonte(10, True), fill=cor)
        d.text((fx + 94, y + 3), achado["regra"], font=fonte(11), fill=TINTA)
        y += 26
    d.text((60, 420), f"{len(rel['achados'])} achados · 1 crítico · 4 altos",
           font=fonte(15), fill=(239, 227, 200))
    return img


def main():
    rel = dados_demo()
    quadros = []
    for i in range(12):
        avanco = min(i * 34, 238)
        quadros.append(cena(rel, avanco, pressionado=(i % 3 == 1)))
    quadros[0].save(RAIZ / "assets" / "print.png")
    # print final: fita já avançada um pouco, manipulador solto
    cena(rel, 102, False).save(RAIZ / "assets" / "print.png")
    quadros[0].save(RAIZ / "assets" / "demo.gif", save_all=True,
                    append_images=quadros[1:], duration=220, loop=0)
    print("assets gerados: demo.gif e print.png (820x460)")
    return 0


if __name__ == "__main__":
    sys.exit(main())
