#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif do ARA 890 com PIL.

Desenha a mesa de dobrar: tampo de madeira, folhas coloridas viradas,
o tsuru no centro e a etiqueta do plano. No gif, uma folha quadrada vai
se dobrando painel a painel até virar o tsuru. Determinístico.
"""
import math
import os
import sys

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
SERIF = "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf"
SERIF_B = "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf"
CORES = [(242, 193, 78), (232, 140, 160), (127, 181, 163),
         (143, 184, 221), (233, 226, 208), (217, 140, 95)]


def fonte(caminho, tamanho):
    try:
        return ImageFont.truetype(caminho, tamanho)
    except OSError:
        return ImageFont.load_default()


def mesa(largura, altura):
    img = Image.new("RGB", (largura, altura), (125, 95, 64))
    d = ImageDraw.Draw(img)
    for y in range(0, altura, 110):
        d.line([(0, y), (largura, y)], fill=(105, 78, 50), width=3)
        d.line([(0, y + 3), (largura, y + 3)], fill=(140, 108, 74), width=1)
    return img


def folha(img, cx, cy, lado, cor, angulo):
    """Folha quadrada virada, com a diagonal marcada e sombra."""
    camada = Image.new("RGBA", (lado + 40, lado + 40), (0, 0, 0, 0))
    d = ImageDraw.Draw(camada)
    d.rectangle([24, 24, 24 + lado, 24 + lado], fill=(0, 0, 0, 70))
    d.rectangle([16, 16, 16 + lado, 16 + lado], fill=cor + (255,),
                outline=(90, 70, 45, 255), width=2)
    d.line([(16, 16 + lado), (16 + lado, 16)], fill=(0, 0, 0, 45), width=2)
    d.polygon([(16, 16 + lado), (16 + lado, 16), (16 + lado, 16 + lado)],
              fill=(0, 0, 0, 28))
    camada = camada.rotate(angulo, expand=True, resample=Image.BICUBIC)
    img.paste(camada, (int(cx - camada.width / 2), int(cy - camada.height / 2)),
              camada)


def tsuru(img, cx, cy, escala=1.0):
    d = ImageDraw.Draw(img)
    def p(x, y):
        return (cx + (x - 170) * escala, cy + (y - 140) * escala)
    pecas = [
        ([(170, 150), (40, 60), (150, 190)], (233, 226, 208)),
        ([(170, 150), (300, 60), (190, 190)], (247, 241, 227)),
        ([(150, 190), (170, 150), (190, 190), (170, 215)], (217, 205, 178)),
        ([(170, 150), (235, 80), (245, 70), (190, 175)], (255, 253, 246)),
        ([(245, 70), (268, 84), (238, 88)], (242, 193, 78)),
        ([(170, 150), (105, 85), (95, 78), (150, 175)], (233, 226, 208)),
    ]
    for pontos, cor in pecas:
        d.polygon([p(x, y) for x, y in pontos], fill=cor,
                  outline=(138, 115, 85), width=max(1, int(2 * escala)))
    ex, ey = p(240, 76)
    r = max(2, 3.5 * escala)
    d.ellipse([ex - r, ey - r, ex + r, ey + r], fill=(74, 52, 33))


def print_png():
    img = mesa(1200, 760)
    d = ImageDraw.Draw(img)
    d.text((48, 34), "Mesa de Dobrar · ARA 890 Origami & Papercraft",
           font=fonte(SERIF_B, 34), fill=(247, 241, 227))
    d.text((48, 80), "uma folha quadrada e as duas mãos · 127.0.0.1:8900",
           font=fonte(SERIF, 20), fill=(232, 220, 196))
    folha(img, 210, 300, 220, CORES[0], 9)
    folha(img, 330, 470, 220, CORES[1], -7)
    folha(img, 470, 270, 170, CORES[2], -14)
    folha(img, 560, 560, 180, CORES[3], 5)
    tsuru(img, 470, 440, 1.25)
    # etiqueta do plano
    d = ImageDraw.Draw(img)
    d.rounded_rectangle([790, 150, 1152, 420], 6, fill=(243, 229, 200),
                        outline=(160, 130, 90), width=2)
    linhas = ["Tsuru (grua)", "dificuldade 4 de 5 · 7 dobras",
              "papel de 15 cm, mão iniciante", "peça pronta com ~14.3 cm",
              "~40.5 min por peça", "~405 min para 10 tsurus",
              "", "mil tsurus, um desejo."]
    for i, linha in enumerate(linhas):
        d.text((816, 172 + i * 30), linha,
               font=fonte(SERIF_B if i == 0 else SERIF, 20), fill=(91, 65, 38))
    # fileira de painéis do diagrama
    for i in range(6):
        x = 790 + i * 62
        d.rounded_rectangle([x, 470, x + 52, 560], 6, fill=(255, 253, 246),
                            outline=(216, 203, 178), width=2)
        d.rectangle([x + 8, 492, x + 44, 528], fill=CORES[i],
                    outline=(138, 115, 85), width=2)
        d.line([(x + 8, 528), (x + 44, 492)], fill=(176, 48, 79), width=2)
        d.ellipse([x + 4, 474, x + 24, 494], fill=(176, 48, 79))
        d.text((x + 10, 477), str(i + 1), font=fonte(SERIF_B, 14),
               fill=(255, 247, 234))
    d.text((790, 580), "diagrama passo a passo, painel a painel",
           font=fonte(SERIF, 19), fill=(232, 220, 196))
    img.save(os.path.join(RAIZ, "assets", "print.png"))


def demo_gif():
    quadros = []
    etapas = ["folha quadrada", "base preliminar", "dobra pétala",
              "base do pássaro", "pescoço e cauda", "cabeça e asas", "tsuru!"]
    for i, etapa in enumerate(etapas):
        img = mesa(760, 560)
        d = ImageDraw.Draw(img)
        d.text((36, 26), "ARA 890 · dobrando um tsuru",
               font=fonte(SERIF_B, 27), fill=(247, 241, 227))
        # a folha encolhe e gira conforme dobra; no fim, o tsuru
        if i < len(etapas) - 1:
            lado = int(300 - i * 26)
            folha(img, 380, 300, lado, CORES[i % len(CORES)], i * 9 - 18)
            if i >= 2:  # asas começando a aparecer
                tsuru(img, 380, 320, 0.45 + i * 0.09)
        else:
            folha(img, 190, 430, 170, CORES[0], 9)
            folha(img, 590, 150, 150, CORES[1], -7)
            tsuru(img, 380, 300, 1.35)
        d.text((36, 512), f"{i + 1}. {etapa}", font=fonte(SERIF, 22),
               fill=(232, 220, 196))
        quadros.append(img)
    quadros += [quadros[-1]] * 5
    quadros[0].save(os.path.join(RAIZ, "assets", "demo.gif"),
                    save_all=True, append_images=quadros[1:],
                    duration=420, loop=0)


def main():
    print_png()
    demo_gif()
    print("assets gerados: print.png e demo.gif")


if __name__ == "__main__":
    sys.exit(main())
