#!/usr/bin/env python3
"""Gera assets/demo.gif e assets/print.png (820x460) do ARA 408 Contrato.

A folha é a escritura do cartório sobre a mesa: brasão e papel timbrado
com moldura dupla, as rotas do exemplo lavradas como cláusulas numeradas
com alíneas em tinta azul, linha de assinatura com rubrica e, no fim, o
selo em relevo dourado de borda serrilhada aposto sobre a moldura.
Determinístico, só Pillow. Uso: python3 tools/make_gifs.py
"""
import math
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

ROOT = Path(__file__).resolve().parent.parent
W, H = 820, 460
MESA = (56, 38, 26)
FOLHA = (250, 244, 227)
TINTA = (38, 32, 26)
BORDO = (109, 31, 22)
OURO_ESC = (122, 92, 46)
OURO = (185, 143, 46)
OURO_CLARO = (246, 223, 154)
CANETA = (29, 63, 174)      # tinta azul de esferográfica
VERDE = (39, 84, 63)
VERMELHO = (140, 29, 18)
MUDO = (93, 79, 56)

FONT_DIRS = ["/usr/share/fonts/truetype/dejavu", "/usr/share/fonts/truetype/liberation"]


def font(name, size):
    for d in FONT_DIRS:
        p = Path(d) / name
        if p.exists():
            return ImageFont.truetype(str(p), size)
    return ImageFont.load_default()


SERIF = lambda s: font("DejaVuSerif.ttf", s)          # noqa: E731
SERIF_B = lambda s: font("DejaVuSerif-Bold.ttf", s)   # noqa: E731
SERIF_I = lambda s: font("DejaVuSerif-Italic.ttf", s)  # noqa: E731
MONO = lambda s: font("DejaVuSansMono.ttf", s)        # noqa: E731

# (tipo, texto, nota) — "clausula" abre cláusula; "alinea" é rota lavrada.
LINHAS = [
    ("clausula", "Cláusula 1ª — das operações que conferem", ""),
    ("alinea", "a)  GET    /saude", "confere"),
    ("alinea", "b)  GET    /usuarios", "confere"),
    ("alinea", "c)  POST   /usuarios", "confere"),
    ("alinea", "d)  GET    /usuarios/{id}", "confere"),
    ("clausula", "Cláusula 2ª — da rota sem contrato", ""),
    ("alinea", "a)  GET    /metricas", "fora da escritura"),
    ("clausula", "Cláusula 3ª — do contrato sem rota", ""),
    ("alinea", "a)  DELETE /usuarios/{id}", "prometida, ausente"),
    ("alinea", "b)  GET    /pedidos", "prometida, ausente"),
]


def brasao(d, cx, cy, s=1.0):
    """Escudo bordô com a balança, em miniatura."""
    def p(x, y):
        return (cx + (x - 100) * s, cy + (y - 100) * s)
    escudo = [p(100, 8), p(168, 28), p(168, 92), p(150, 140), p(100, 184),
              p(50, 140), p(32, 92), p(32, 28)]
    d.polygon(escudo, fill=BORDO, outline=OURO_ESC, width=max(1, round(4 * s)))
    w = max(1, round(4 * s))
    creme = (243, 231, 200)
    d.line([p(100, 42), p(100, 126)], fill=creme, width=w)
    d.line([p(56, 60), p(144, 60)], fill=creme, width=w)
    for x in (56, 144):
        d.line([p(x, 60), p(x - 16, 92)], fill=creme, width=w)
        d.line([p(x, 60), p(x + 16, 92)], fill=creme, width=w)
        d.arc([p(x - 18, 80), p(x + 18, 104)], 0, 180, fill=creme, width=w)
    d.line([p(78, 140), p(122, 140)], fill=creme, width=w)
    d.ellipse([p(94, 36), p(106, 48)], fill=OURO_CLARO)


def selo_relevo(d, cx, cy, r):
    """Selo dourado serrilhado, como o da folha web."""
    pts = []
    for i in range(72):
        rr = r if i % 2 == 0 else r * 0.92
        a = math.pi * i / 36 - math.pi / 2
        pts.append((cx + rr * math.cos(a), cy + rr * math.sin(a)))
    d.polygon(pts, fill=OURO, outline=(124, 90, 16), width=2)
    d.ellipse([cx - r * .82, cy - r * .82, cx + r * .82, cy + r * .82],
              outline=OURO_CLARO, width=2)
    d.ellipse([cx - r * .76, cy - r * .76, cx + r * .76, cy + r * .76],
              outline=(138, 100, 20), width=2)
    d.ellipse([cx - r * .47, cy - r * .47, cx + r * .47, cy + r * .47],
              outline=(138, 100, 20), width=1)
    # letras em arco: CONFERIDO E SELADO
    texto = "CONFERIDO E SELADO · "
    for i, ch in enumerate(texto):
        a = -math.pi / 2 + i * 2 * math.pi / len(texto)
        x, y = cx + r * .65 * math.cos(a), cy + r * .65 * math.sin(a)
        d.text((x, y), ch, font=SERIF_B(8), fill=(95, 67, 10), anchor="mm")
    d.text((cx, cy - 8), "408", font=SERIF_B(24), fill=(95, 67, 10), anchor="mm")
    d.text((cx, cy + 14), "CONTRATO", font=SERIF(7), fill=(95, 67, 10), anchor="mm")


def rubrica(d, x, y, largura=120):
    pts = [(x + largura * t / 60,
            y + 9 * math.sin(t / 60 * math.pi * 4.2) * (1 - t / 90))
           for t in range(61)]
    d.line(pts, fill=CANETA, width=2)


def quadro(reveladas, com_selo):
    img = Image.new("RGB", (W, H), MESA)
    d = ImageDraw.Draw(img, "RGBA")
    for x in range(0, W, 148):  # tábuas da mesa
        d.line([x, 0, x, H], fill=(0, 0, 0, 42), width=2)
    d.rectangle([58, 14, W - 58, H - 14], fill=FOLHA, outline=(169, 143, 95), width=1)
    d.rectangle([72, 28, W - 72, H - 28], outline=OURO_ESC, width=3)
    d.rectangle([78, 34, W - 78, H - 34], outline=(179, 155, 103), width=1)
    d.text((W // 2, 262), "408", font=SERIF_B(160), fill=(241, 232, 206), anchor="mm")
    brasao(d, W // 2, 62, s=0.30)
    d.text((W // 2, 102), "C A R T Ó R I O   D E   C O N T R A T O S   D E   A P I",
           font=SERIF(12), fill=BORDO, anchor="mm")
    d.text((W // 2, 126), "ARA 408 — Contrato", font=SERIF(27), fill=TINTA, anchor="mm")
    d.text((W // 2, 150), "Escritura de conferência · API da Loja v1 × código",
           font=SERIF_I(13.5), fill=MUDO, anchor="mm")
    y = 176
    for i, (tipo, texto, nota) in enumerate(LINHAS):
        if i >= reveladas:
            break
        if tipo == "clausula":
            d.text((104, y), texto, font=SERIF_B(14.5), fill=TINTA, anchor="lm")
        else:
            ok = nota == "confere"
            d.text((132, y), texto, font=MONO(14.5), fill=CANETA, anchor="lm")
            d.text((452, y), "— " + nota, font=SERIF_I(13.5),
                   fill=VERDE if ok else VERMELHO, anchor="lm")
        y += 21
    if reveladas >= len(LINHAS):
        d.text((104, H - 80), "cobertura lavrada: 66,7%  ·  v1 → v2: 5 rescisões, 2 aditamentos",
               font=SERIF_I(13.5), fill=TINTA, anchor="lm")
        rubrica(d, 118, H - 58)
        d.line([104, H - 48, 258, H - 48], fill=TINTA, width=1)
        d.text((181, H - 38), "O TABELIÃO", font=SERIF(9.5), fill=MUDO, anchor="mm")
    if com_selo:
        selo_relevo(d, W - 128, H - 76, 56)
    return img


def main():
    frames = [quadro(0, False)]
    for n in range(1, len(LINHAS) + 1):
        frames.append(quadro(n, False))
    frames.append(quadro(len(LINHAS), True))
    frames.append(quadro(len(LINHAS), True))
    assets = ROOT / "assets"
    assets.mkdir(exist_ok=True)
    frames[0].save(assets / "demo.gif", save_all=True, append_images=frames[1:],
                   duration=[650] + [380] * len(LINHAS) + [850, 1600], loop=0)
    quadro(len(LINHAS), True).save(assets / "print.png")
    print("demo.gif e print.png gerados em", assets)


if __name__ == "__main__":
    main()
