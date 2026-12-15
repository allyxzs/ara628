#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) com PIL.

Cena: guarita com holofote varrendo a noite + radar circular com os três
sites da demo como pontos luminosos. Valores reais da demo (conferidos):
180 registros, uptime geral 95,56%, loja 95,00% (p95 170 ms),
blog 100,00% (p95 118 ms), api 91,67% (p95 73 ms), 5 incidentes,
3 mudanças de hash. O GIF anima a varredura do radar e o holofote.
"""
import math
import random
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

RAIZ = Path(__file__).resolve().parent.parent
W, H = 820, 460
FONTES = "/usr/share/fonts/truetype/dejavu/"


def fonte(nome, tamanho):
    try:
        return ImageFont.truetype(FONTES + nome, tamanho)
    except OSError:
        return ImageFont.load_default()


TITULO = fonte("DejaVuSans-Bold.ttf", 30)
SUB = fonte("DejaVuSans.ttf", 16)
MONO = fonte("DejaVuSansMono.ttf", 15)
MONO_P = fonte("DejaVuSansMono.ttf", 13)

SITES = [  # nome, uptime, p95, cor, ângulo, raio (mais longe = mais queda)
    ("loja.exemplo", "95,00%", 170, (255, 209, 102), 35, 92),
    ("blog.exemplo", "100,00%", 118, (123, 216, 143), 172, 52),
    ("api.exemplo", "91,67%", 73, (110, 198, 255), 310, 118),
]


def cena(quadro, total=12):
    img = Image.new("RGB", (W, H), (7, 17, 32))
    d = ImageDraw.Draw(img, "RGBA")
    # céu em degradê simples + estrelas determinísticas
    for y in range(360):
        t = y / 360
        d.line([(0, y), (W, y)], fill=(int(7 + 7 * t), int(17 + 18 * t), int(32 + 16 * t)))
    rng = random.Random(628)
    for _ in range(90):
        x, y = rng.uniform(0, W), rng.uniform(0, 300)
        r = rng.choice([1, 1, 2])
        d.ellipse([x - r, y - r, x + r, y + r], fill=(207, 232, 255, 200))
    d.ellipse([742, 26, 786, 70], fill=(244, 236, 210))  # lua
    d.ellipse([742, 26, 786, 70], outline=(244, 236, 210, 90), width=10)

    ang = 2 * math.pi * quadro / total
    # holofote: cone da guarita varrendo em vaivém
    balanco = math.sin(ang) * 0.22
    origem = (196, 218)
    for i, alcance in enumerate((430, 400, 365)):
        a1, a2 = -0.32 + balanco, 0.18 + balanco
        d.polygon([origem,
                   (origem[0] + alcance * math.cos(a1), origem[1] + alcance * math.sin(a1)),
                   (origem[0] + alcance * math.cos(a2), origem[1] + alcance * math.sin(a2))],
                  fill=(255, 233, 160, 26 + i * 16))

    # chão e cerca
    d.rectangle([0, 360, W, H], fill=(14, 42, 30))
    d.line([(0, 360), (W, 360)], fill=(29, 74, 48), width=3)
    for x in range(252, 800, 46):
        d.rectangle([x, 330, x + 7, 362], fill=(61, 42, 22))
    d.rectangle([252, 336, 800, 341], fill=(61, 42, 22))

    # guarita
    d.polygon([(28, 196), (118, 118), (208, 196)], fill=(91, 45, 32))
    d.rectangle([48, 196, 188, 362], fill=(138, 90, 54), outline=(74, 47, 26), width=4)
    for y in range(212, 362, 16):
        d.line([(48, y), (188, y)], fill=(124, 79, 46), width=2)
    d.rectangle([68, 220, 122, 274], fill=(255, 201, 77), outline=(74, 47, 26), width=4)
    d.line([(95, 220), (95, 274)], fill=(74, 47, 26), width=4)
    d.line([(68, 247), (122, 247)], fill=(74, 47, 26), width=4)
    d.rectangle([140, 252, 176, 362], fill=(74, 47, 26), outline=(51, 32, 15), width=3)
    d.ellipse([146, 302, 154, 310], fill=(255, 209, 102))
    d.rectangle([128, 196, 176, 220], fill=(18, 53, 36), outline=(255, 209, 102), width=2)
    d.text((136, 200), "628", font=MONO, fill=(255, 209, 102))
    d.ellipse([186, 208, 206, 228], fill=(255, 243, 196))  # lâmpada do holofote
    d.ellipse([178, 200, 214, 236], outline=(255, 233, 160, 110), width=8)

    # radar
    cx, cy, r = 598, 196, 152
    d.ellipse([cx - r, cy - r, cx + r, cy + r], fill=(10, 36, 22), outline=(46, 125, 79), width=5)
    for rr in (38, 76, 114):
        d.ellipse([cx - rr, cy - rr, cx + rr, cy + rr], outline=(46, 125, 79, 170), width=2)
    d.line([(cx - r, cy), (cx + r, cy)], fill=(46, 125, 79, 170), width=2)
    d.line([(cx, cy - r), (cx, cy + r)], fill=(46, 125, 79, 170), width=2)
    # varredura girando
    for i in range(26):
        a = ang - i * 0.028
        d.line([(cx, cy), (cx + r * math.cos(a), cy + r * math.sin(a))],
               fill=(123, 216, 143, max(0, 150 - i * 6)), width=3)
    for nome, uptime, p95, cor, graus, raio in SITES:
        a = math.radians(graus)
        x, y = cx + raio * math.cos(a), cy + raio * math.sin(a)
        # brilha mais quando a varredura passa
        dif = abs((ang - a + math.pi) % (2 * math.pi) - math.pi)
        brilho = max(0.35, 1 - dif / 1.4)
        rr = 8 + 5 * brilho
        d.ellipse([x - rr - 6, y - rr - 6, x + rr + 6, y + rr + 6],
                  fill=cor + (int(70 * brilho),))
        d.ellipse([x - 8, y - 8, x + 8, y + 8], fill=cor, outline=(8, 26, 16), width=2)
        d.text((x + 13, y - 8), nome, font=MONO_P, fill=(207, 232, 210))

    # título e livro de ronda (faixa inferior com os valores da demo)
    d.text((36, 26), "ARA 628 · Sentinela Web", font=TITULO, fill=(232, 243, 226))
    d.text((36, 64), "guarita com radar — disponibilidade e mudanças",
           font=SUB, fill=(185, 210, 189))
    d.rectangle([28, 378, 792, 438], fill=(246, 238, 216))
    d.rectangle([28, 378, 42, 438], fill=(91, 45, 32))
    d.text((56, 386), "ronda (simulação local): 180 registros · uptime 95,56% · "
                      "5 incidentes · 3 mudanças de hash", font=MONO_P, fill=(44, 36, 22))
    d.text((56, 410), "loja 95,00% p95 170 ms · blog 100,00% p95 118 ms · "
                      "api 91,67% p95 73 ms", font=MONO_P, fill=(87, 73, 44))
    return img


def main():
    assets = RAIZ / "assets"
    assets.mkdir(exist_ok=True)
    cena(2).save(assets / "print.png")
    quadros = [cena(i) for i in range(12)]
    quadros[0].save(assets / "demo.gif", save_all=True, append_images=quadros[1:],
                    duration=180, loop=0)
    print("assets/print.png e assets/demo.gif (820x460, 12 quadros) gerados")


if __name__ == "__main__":
    main()
