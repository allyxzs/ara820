#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) do ARA 820 ·
Arquitetura Conceitual: ateliê de maquetes — base de corte verde,
volumes brancos de papelão, estilete/cola e o sol girando sobre a
maquete no GIF. Dados reais da demo: 11 ambientes, 114,3 m² úteis,
aproveitamento 42,7%, nota de insolação 7,4."""
import math
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

RAIZ = Path(__file__).resolve().parent.parent
W, H = 820, 460
TINTA = (59, 51, 42)
MARROM = (122, 106, 82)
TERRACOTA = (179, 84, 46)
# (nome, área m²) da demo, na ordem da planta
AMBIENTES = [
    ("Sala", 28.0, (232, 217, 184)), ("Var.", 7.0, (232, 217, 184)),
    ("Coz.", 11.4, (195, 212, 220)), ("Lav.", 4.5, (195, 212, 220)),
    ("Suíte", 15.5, (207, 220, 195)), ("Q2", 11.0, (207, 220, 195)),
    ("Q3", 11.0, (207, 220, 195)), ("Estudo", 8.5, (207, 220, 195)),
]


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


def cena(angulo_sol):
    img = Image.new("RGB", (W, H), (185, 200, 180))
    d = ImageDraw.Draw(img)
    # base de corte quadriculada
    for x in range(0, W, 24):
        d.line([(x, 0), (x, H)], fill=(168, 186, 160))
    for y in range(0, H, 24):
        d.line([(0, y), (W, y)], fill=(168, 186, 160))
    for x in range(0, W, 120):
        d.line([(x, 0), (x, H)], fill=(150, 170, 142), width=2)
    for y in range(0, H, 120):
        d.line([(0, y), (W, y)], fill=(150, 170, 142), width=2)

    d.text((36, 30), "ARA 820 · Arquitetura Conceitual", font=fonte(31, True), fill=TINTA)
    d.text((36, 70), "casa 3 quartos com suíte · terreno 12×25 m · planta esquemática",
           font=fonte(16), fill=(76, 68, 54))

    # prancha da maquete (papelão)
    d.rectangle([44, 116, 516, 420], fill=(246, 241, 229), outline=MARROM, width=2)
    d.text((60, 126), "maquete de estudo — volumes proporcionais à área",
           font=fonte(14), fill=MARROM)
    # sol girando sobre a maquete + raios
    cx, cy, raio = 280, 300, 150
    sx = cx + raio * math.cos(math.radians(angulo_sol))
    sy = cy - 120 * math.sin(math.radians(angulo_sol))
    for k in range(8):
        a = math.radians(k * 45 + angulo_sol)
        d.line([(sx + 20 * math.cos(a), sy + 20 * math.sin(a)),
                (sx + 30 * math.cos(a), sy + 30 * math.sin(a))],
               fill=(217, 164, 65), width=3)
    d.ellipse([sx - 18, sy - 18, sx + 18, sy + 18], fill=(247, 215, 116), outline=(217, 164, 65), width=2)
    # arco do percurso do sol (L -> N -> O)
    d.arc([cx - raio, cy - 120, cx + raio, cy + 120], 180, 360, fill=(217, 164, 65), width=2)
    d.text((cx - raio - 14, cy - 8), "L", font=fonte(14, True), fill=TINTA)
    d.text((cx + raio + 4, cy - 8), "O", font=fonte(14, True), fill=TINTA)
    d.text((cx - 5, cy - 142), "N", font=fonte(14, True), fill=TERRACOTA)

    # volumes brancos sobre a prancha (base em y=396)
    base_y = 396
    x = 64
    larguras = [78, 36, 48, 32, 58, 46, 46, 42]
    for (nome, area, cor), larg in zip(AMBIENTES, larguras):
        alt = 26 + area * 4.6
        # sombra projetada conforme o sol
        sombra = int(26 * math.cos(math.radians(angulo_sol)))
        d.polygon([(x, base_y), (x + larg, base_y), (x + larg + sombra, base_y - 14),
                   (x + sombra, base_y - 14)], fill=(216, 205, 178))
        # face frontal + topo inclinado (papelão cortado)
        d.rectangle([x, base_y - alt, x + larg, base_y], fill=(255, 253, 246), outline=TINTA, width=2)
        d.polygon([(x, base_y - alt), (x + 12, base_y - alt - 12),
                   (x + larg + 12, base_y - alt - 12), (x + larg, base_y - alt)],
                  fill=cor, outline=TINTA, width=2)
        d.polygon([(x + larg, base_y - alt), (x + larg + 12, base_y - alt - 12),
                   (x + larg + 12, base_y - 12), (x + larg, base_y)],
                  fill=(232, 224, 204), outline=TINTA, width=2)
        d.text((x + 2, base_y + 5), nome, font=fonte(10), fill=TINTA)
        x += larg + 6

    # cartão de índices (papelão) à direita
    d.rectangle([540, 116, 788, 420], fill=(217, 195, 154), outline=(169, 141, 95), width=2)
    linhas = [
        ("Índices do estudo", True, (122, 74, 33), 19),
        ("11 ambientes", False, TINTA, 17),
        ("área útil 114,3 m²", False, TINTA, 17),
        ("construída ≈ 128,0 m²", False, TINTA, 17),
        ("aproveitamento 42,7%", False, TINTA, 17),
        ("iluminação média 21,6%", False, TINTA, 17),
        ("insolação 7,4 de 10", True, TERRACOTA, 19),
        ("implantação 11,3 × 13,5 m", False, TINTA, 16),
        ("", False, TINTA, 12),
        ("sala 28,0 m² · jan. L", False, MARROM, 15),
        ("suíte 15,5 m² · jan. L", False, MARROM, 15),
        ("quartos N/L · estudo NE", False, MARROM, 15),
    ]
    y = 130
    for texto, negrito, cor, tam in linhas:
        d.text((562, y), texto, font=fonte(tam, negrito), fill=cor)
        y += 23
    # estilete e cola sobre a base de corte
    d.polygon([(560, 438), (640, 438), (668, 448), (560, 448)], fill=(90, 90, 96), outline=TINTA)
    d.polygon([(640, 438), (668, 448), (640, 448)], fill=(200, 204, 210), outline=TINTA)
    d.rectangle([700, 424, 730, 452], fill=(255, 253, 246), outline=TINTA, width=2)
    d.polygon([(706, 424), (724, 424), (715, 406)], fill=TERRACOTA, outline=TINTA)
    d.text((703, 434), "cola", font=fonte(11), fill=TINTA)
    return img


def main():
    assets = RAIZ / "assets"
    assets.mkdir(exist_ok=True)
    cena(90).save(assets / "print.png")
    quadros = [cena(15 + i * 150 / 11) for i in range(12)]
    quadros[0].save(assets / "demo.gif", save_all=True, append_images=quadros[1:],
                    duration=360, loop=0)
    print("print.png e demo.gif gerados em", assets)


if __name__ == "__main__":
    main()
