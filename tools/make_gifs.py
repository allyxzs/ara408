#!/usr/bin/env python3
"""Gera assets/demo.gif e assets/print.png (820x460) do ARA 408 Contrato.

Tema cartório: papel timbrado, cláusulas conferidas uma a uma e o selo
de cera carimbado no fim. Determinístico, só Pillow.
Uso: python3 tools/make_gifs.py
"""
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

ROOT = Path(__file__).resolve().parent.parent
W, H = 820, 460
PAPEL = (247, 241, 227)
FOLHA = (251, 246, 233)
TINTA = (43, 33, 24)
CERA = (138, 51, 36)
CERA_ESCURA = (103, 31, 19)
OURO = (201, 185, 143)
VERDE = (46, 107, 79)
MUDO = (107, 90, 68)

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

LINHAS = [
    ("GET    /saude", True, "confere"),
    ("GET    /usuarios", True, "confere"),
    ("POST   /usuarios", True, "confere"),
    ("GET    /usuarios/{id}", True, "confere"),
    ("GET    /metricas", False, "rota sem contrato"),
    ("DELETE /usuarios/{id}", False, "contrato sem rota"),
    ("GET    /pedidos", False, "contrato sem rota"),
]


def selo(d, cx, cy, r, alpha=255):
    d.ellipse([cx - r, cy - r, cx + r, cy + r], fill=CERA + (alpha,),
              outline=CERA_ESCURA + (alpha,), width=4)
    d.ellipse([cx - r + 12, cy - r + 12, cx + r - 12, cy + r - 12],
              outline=(247, 232, 216, alpha), width=2)
    d.text((cx, cy - 16), "408", font=SERIF_B(26), fill=(247, 232, 216, alpha),
           anchor="mm")
    d.text((cx, cy + 14), "CONFERIDO", font=SERIF(11),
           fill=(247, 232, 216, alpha), anchor="mm")


def quadro(reveladas, com_selo):
    img = Image.new("RGB", (W, H), PAPEL)
    d = ImageDraw.Draw(img, "RGBA")
    d.rectangle([26, 18, W - 26, H - 18], fill=FOLHA, outline=OURO, width=1)
    d.rectangle([38, 30, W - 38, H - 30], outline=CERA, width=2)
    d.rectangle([44, 36, W - 44, H - 36], outline=CERA, width=1)
    d.text((W // 2, 62), "C A R T Ó R I O   D E   C O N T R A T O S   D E   A P I",
           font=SERIF(13), fill=CERA, anchor="mm")
    d.text((W // 2, 98), "ARA 408 — Contrato", font=SERIF(34), fill=TINTA, anchor="mm")
    d.text((W // 2, 126), "Assinado, selado, conferido.", font=SERIF_I(16),
           fill=MUDO, anchor="mm")
    d.line([90, 146, W - 90, 146], fill=CERA, width=2)
    d.line([90, 150, W - 90, 150], fill=CERA, width=1)
    d.text((96, 172), "contrato × código — API da Loja v1", font=SERIF_I(15),
           fill=MUDO, anchor="lm")
    y = 202
    for i, (rota, ok, nota) in enumerate(LINHAS):
        if i >= reveladas:
            break
        cor = VERDE if ok else CERA
        if ok:
            d.line([102, y, 108, y + 6, 120, y - 7], fill=cor, width=3)
        else:
            d.text((110, y), "!", font=SERIF_B(17), fill=cor, anchor="mm")
        d.text((140, y), rota, font=MONO(16), fill=TINTA, anchor="lm")
        d.text((470, y), nota, font=SERIF_I(15), fill=cor, anchor="lm")
        y += 30
    if reveladas >= len(LINHAS):
        d.text((96, H - 52), "cobertura 66,7% · v1 → v2: 5 quebras, 2 compatíveis",
               font=MONO(14), fill=TINTA, anchor="lm")
    if com_selo:
        selo(d, W - 150, H - 108, 62)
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
                   duration=[700] + [420] * len(LINHAS) + [900, 1600], loop=0)
    quadro(len(LINHAS), True).save(assets / "print.png")
    print("demo.gif e print.png gerados em", assets)


if __name__ == "__main__":
    main()
