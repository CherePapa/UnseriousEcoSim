"""Генератор иконки Unserious EcoSim.

Рисует иконку 1024x1024 в стиле «серьёзная экономика, несерьёзные гуси»:
тёмно-синий щит с золотой гекс-медалью, гусём в короне, пшеницей и шестерёнкой.
Сохраняет assets/app-icon.png (1024), assets/app-icon.ico (256/128/64/48/32/16)
и копию для интерфейса desktop-ui/public/app-icon.png.
"""

from __future__ import annotations

import math
import os
import shutil
from PIL import Image, ImageChops, ImageDraw, ImageFilter

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
ASSETS = os.path.join(ROOT, "assets")
PUBLIC = os.path.join(ROOT, "desktop-ui", "public")

S = 2048  # рабочее разрешение (потом уменьшаем в 2 раза)
OUT = 1024


def rgba(hex_color: str, alpha: int = 255) -> tuple[int, int, int, int]:
    h = hex_color.lstrip("#")
    return int(h[0:2], 16), int(h[2:4], 16), int(h[4:6], 16), alpha


def lerp(a: float, b: float, t: float) -> float:
    return a + (b - a) * t


def mix(c1: str, c2: str, t: float) -> tuple[int, int, int, int]:
    a, b = rgba(c1), rgba(c2)
    return tuple(int(lerp(a[i], b[i], t)) for i in range(3)) + (255,)


def bezier(p0, p1, p2, p3, steps=28):
    pts = []
    for i in range(steps + 1):
        t = i / steps
        mt = 1 - t
        x = mt**3 * p0[0] + 3 * mt**2 * t * p1[0] + 3 * mt * t**2 * p2[0] + t**3 * p3[0]
        y = mt**3 * p0[1] + 3 * mt**2 * t * p1[1] + 3 * mt * t**2 * p2[1] + t**3 * p3[1]
        pts.append((x, y))
    return pts


def hex_points(cx, cy, r, rot=-90):
    pts = []
    for i in range(6):
        a = math.radians(rot + 60 * i)
        pts.append((cx + r * math.cos(a), cy + r * math.sin(a)))
    return pts


def vertical_gradient(w, h, top: str, bottom: str) -> Image.Image:
    grad = Image.new("RGBA", (1, h))
    px = grad.load()
    a, b = rgba(top), rgba(bottom)
    for y in range(h):
        t = y / max(1, h - 1)
        px[0, y] = tuple(int(lerp(a[i], b[i], t)) for i in range(3)) + (255,)
    return grad.resize((w, h))


def radial_gradient(w, h, inner: str, outer: str, scale=1.0) -> Image.Image:
    # Радиальный градиент из центра через Image.radial_gradient (L).
    size = 256
    mask = Image.radial_gradient("L").resize((size, size), Image.BILINEAR)
    a, b = rgba(inner), rgba(outer)
    r = Image.new("RGBA", (size, size))
    pa = r.load()
    mp = mask.load()
    for y in range(size):
        for x in range(size):
            t = mp[x, y] / 255.0
            pa[x, y] = (int(lerp(a[0], b[0], t)), int(lerp(a[1], b[1], t)), int(lerp(a[2], b[2], t)), 255)
    return r.resize((w, h), Image.LANCZOS)


def ellipse_rot(draw: ImageDraw.ImageDraw, cx, cy, rx, ry, angle_deg, fill, outline=None, width=1):
    # Повёрнутый эллипс через временный слой.
    pad = int(max(rx, ry) * 2 + 8)
    tmp = Image.new("RGBA", (pad, pad), (0, 0, 0, 0))
    d = ImageDraw.Draw(tmp)
    d.ellipse([pad / 2 - rx, pad / 2 - ry, pad / 2 + rx, pad / 2 + ry], fill=fill, outline=outline, width=width)
    tmp = tmp.rotate(angle_deg, resample=Image.BICUBIC, expand=False)
    return tmp, (int(cx - pad / 2), int(cy - pad / 2))


def draw_gear(draw: ImageDraw.ImageDraw, cx, cy, r, teeth=10, fill="#e8b24a"):
    pts = []
    inner = r * 0.78
    for i in range(teeth * 4):
        a = 2 * math.pi * i / (teeth * 4)
        rad = r if (i % 4) in (0, 1) else inner
        pts.append((cx + rad * math.cos(a), cy + rad * math.sin(a)))
    draw.polygon(pts, fill=rgba(fill))
    draw.ellipse([cx - r * 0.42, cy - r * 0.42, cx + r * 0.42, cy + r * 0.42], fill=rgba("#16283f"))
    draw.ellipse([cx - r * 0.48, cy - r * 0.48, cx + r * 0.48, cy + r * 0.48], outline=rgba("#f8d77c"), width=10)


def build_master() -> Image.Image:
    img = Image.new("RGBA", (S, S), (0, 0, 0, 0))
    draw = ImageDraw.Draw(img)
    cx, cy = S // 2, S // 2

    # Фон: тёмно-синий щит с мягким скруглением.
    bg_mask = Image.new("L", (S, S), 0)
    ImageDraw.Draw(bg_mask).rounded_rectangle([40, 40, S - 40, S - 40], radius=360, fill=255)
    bg = vertical_gradient(S, S, "#13263e", "#09111d")
    img.paste(bg, (0, 0), bg_mask)
    draw = ImageDraw.Draw(img)

    # Тёплое свечение в центре.
    glow = radial_gradient(S, S, "#28466b", "#0b1320", scale=1.15)
    glow_mask = Image.new("L", (S, S), 0)
    gm = Image.radial_gradient("L").resize((int(S * 1.15), int(S * 1.15)), Image.LANCZOS)
    gx, gy = (S - gm.width) // 2, (S - gm.height) // 2
    glow_mask.paste(gm, (gx, gy))
    glow.putalpha(ImageChops.multiply(glow_mask, bg_mask))
    img.alpha_composite(glow)
    draw = ImageDraw.Draw(img)

    # Тонкая гексагональная сетка на фоне.
    grid = Image.new("RGBA", (S, S), (0, 0, 0, 0))
    gd = ImageDraw.Draw(grid)
    hex_r = 205
    dx = hex_r * math.sqrt(3)
    dy = hex_r * 1.5
    for row in range(-2, 9):
        for col in range(-2, 9):
            hx = col * dx + (dx / 2 if row % 2 else 0)
            hy = row * dy
            pts = hex_points(hx, hy, hex_r, rot=-30)
            gd.polygon(pts, outline=rgba("#8fb4d8", 26), width=4)
    grid.putalpha(ImageChops.multiply(grid.getchannel("A"), bg_mask))
    img.alpha_composite(grid)
    draw = ImageDraw.Draw(img)

    # Лучи-блики по углам.
    for ang in (-38, 38):
        stripe = Image.new("RGBA", (S, S), (0, 0, 0, 0))
        sd = ImageDraw.Draw(stripe)
        sd.polygon([(0, S * 0.52), (S, 0), (S, S * 0.16), (0, S * 0.72)], fill=rgba("#6ea8d8", 16))
        stripe = stripe.rotate(ang, center=(cx, cy), resample=Image.BICUBIC)
        stripe.putalpha(ImageChops.multiply(stripe.getchannel("A"), bg_mask))
        img.alpha_composite(stripe)
    draw = ImageDraw.Draw(img)

    # Тень под медалью.
    shadow = Image.new("RGBA", (S, S), (0, 0, 0, 0))
    sd = ImageDraw.Draw(shadow)
    sd.polygon(hex_points(cx, cy + 34, 655), fill=(0, 0, 0, 150))
    shadow = shadow.filter(ImageFilter.GaussianBlur(34))
    img.alpha_composite(shadow)
    draw = ImageDraw.Draw(img)

    # Золотая гекс-медаль.
    outer_r, inner_r = 640, 520
    gold_grad = vertical_gradient(S, S, "#ffe39a", "#d99a32")
    gold_mask = Image.new("L", (S, S), 0)
    gm_draw = ImageDraw.Draw(gold_mask)
    gm_draw.polygon(hex_points(cx, cy, outer_r), fill=255)
    gm_draw.polygon(hex_points(cx, cy, inner_r), fill=0)
    img.paste(gold_grad, (0, 0), gold_mask)
    draw = ImageDraw.Draw(img)
    # Внешняя и внутренняя обводка медали.
    draw.line(hex_points(cx, cy, outer_r) + [hex_points(cx, cy, outer_r)[0]], fill=rgba("#fff0bd", 210), width=10, joint="curve")
    draw.line(hex_points(cx, cy, inner_r + 22) + [hex_points(cx, cy, inner_r + 22)[0]], fill=rgba("#9c651d", 170), width=8, joint="curve")
    draw.line(hex_points(cx, cy, inner_r) + [hex_points(cx, cy, inner_r)[0]], fill=rgba("#fff0bd", 160), width=10, joint="curve")

    # Тёмное поле внутри медали с лёгким градиентом.
    field_mask = Image.new("L", (S, S), 0)
    ImageDraw.Draw(field_mask).polygon(hex_points(cx, cy, inner_r - 4), fill=255)
    field = radial_gradient(S, S, "#22415f", "#0c1828", scale=1.0)
    img.paste(field, (0, 0), field_mask)
    draw = ImageDraw.Draw(img)
    # Тонкий внутренний гекс-контур.
    draw.line(hex_points(cx, cy, inner_r - 64) + [hex_points(cx, cy, inner_r - 64)[0]], fill=rgba("#8fb4d8", 60), width=6, joint="curve")

    # Декоративные звёздочки на кольце.
    for ang in (-90, -30, 30, 90, 150, 210):
        a = math.radians(ang)
        sx, sy = cx + (outer_r + inner_r) / 2 * math.cos(a), cy + (outer_r + inner_r) / 2 * math.sin(a)
        draw.ellipse([sx - 15, sy - 15, sx + 15, sy + 15], fill=rgba("#8d5b1a", 190))
        draw.ellipse([sx - 8, sy - 10, sx + 4, sy + 2], fill=rgba("#fff0bd", 230))

    # --- Пшеничный колос слева ---
    stem = bezier((760, 1320), (790, 1120), (850, 930), (930, 780), 36)
    draw.line(stem, fill=rgba("#e8b24a"), width=18, joint="curve")
    for i, (px, py) in enumerate(stem[8::5]):
        for side in (-1, 1):
            gx2, gy2 = px + side * 34, py - 8
            tmp, pos = ellipse_rot(draw, gx2, gy2, 42, 21, -55 * side, rgba("#ffe39a"))
            img.alpha_composite(tmp, pos)
    tmp, pos = ellipse_rot(draw, 934, 758, 25, 48, 20, rgba("#ffe39a"))
    img.alpha_composite(tmp, pos)
    draw = ImageDraw.Draw(img)

    # --- Шестерёнка справа внизу ---
    draw_gear(draw, 1330, 1235, 128, teeth=10, fill="#e8b24a")
    draw.ellipse([1330 - 128, 1235 - 128, 1330 + 128, 1235 + 128], outline=rgba("#ffe39a", 200), width=8)

    # --- Гусь в короне ---
    cream = rgba("#fff6df")
    cream_shade = rgba("#ead9b4")
    outline = rgba("#0c1626")
    goose_layer = Image.new("RGBA", (S, S), (0, 0, 0, 0))
    gd = ImageDraw.Draw(goose_layer)

    # Тень гуся.
    shadow_g = Image.new("RGBA", (S, S), (0, 0, 0, 0))
    ImageDraw.Draw(shadow_g).ellipse([820, 1230, 1330, 1380], fill=(0, 0, 0, 110))
    shadow_g = shadow_g.filter(ImageFilter.GaussianBlur(26))
    goose_layer.alpha_composite(shadow_g)
    gd = ImageDraw.Draw(goose_layer)

    # Тело.
    body = [790, 1040, 1290, 1350]
    gd.ellipse(body, fill=cream)
    # Хвост.
    gd.polygon([(800, 1130), (700, 1080), (735, 1170), (690, 1235), (800, 1270)], fill=cream)
    # Шея (плавная S-образная колонна).
    neck_outer = bezier((1030, 1120), (1235, 1060), (1300, 900), (1235, 760), 32)
    neck_inner = bezier((1205, 815), (1230, 930), (1160, 1010), (1030, 1120), 32)
    gd.polygon(neck_outer + neck_inner[1:], fill=cream)
    # Голова.
    gd.ellipse([1125, 680, 1300, 850], fill=cream)
    # Клюв.
    gd.polygon([(1265, 760), (1415, 800), (1260, 835)], fill=rgba("#f0a63a"))
    gd.polygon([(1265, 790), (1370, 805), (1260, 835)], fill=rgba("#d98628"))
    # Глаз.
    gd.ellipse([1198, 744, 1236, 784], fill=outline)
    gd.ellipse([1208, 752, 1220, 764], fill=rgba("#ffffff"))
    # Крыло.
    wing = bezier((880, 1140), (1030, 1100), (1170, 1160), (1210, 1245), 24) + bezier((1210, 1245), (1080, 1300), (930, 1270), (880, 1140), 24)[1:]
    gd.polygon(wing, fill=cream_shade)
    gd.line(bezier((910, 1170), (1040, 1150), (1130, 1185), (1185, 1230), 24), fill=rgba("#c9b587"), width=10, joint="curve")
    # Блик на шее.
    gd.line(bezier((1070, 1090), (1190, 1020), (1235, 900), (1215, 815), 24), fill=rgba("#ffffff", 150), width=16, joint="curve")

    # Корона.
    crown_pts = [(1118, 700), (1130, 630), (1170, 668), (1205, 615), (1238, 668), (1280, 630), (1288, 700)]
    gd.polygon(crown_pts, fill=rgba("#f6c95a"))
    gd.line([(1118, 700), (1288, 700)], fill=rgba("#b77a22"), width=14)
    gd.line(crown_pts, fill=rgba("#fff0bd"), width=8, joint="curve")
    for px, py in ((1130, 620), (1205, 602), (1280, 620)):
        gd.ellipse([px - 13, py - 13, px + 13, py + 13], fill=rgba("#ffe39a"))
    gd.ellipse([1193, 686, 1217, 710], fill=rgba("#e05a5a"))
    gd.ellipse([1150, 682, 1168, 700], fill=rgba("#4aa6d8"))
    gd.ellipse([1240, 682, 1258, 700], fill=rgba("#4aa6d8"))

    img.alpha_composite(goose_layer)
    draw = ImageDraw.Draw(img)

    # Маленькие искры-гексы в углах.
    for sx, sy, r, alpha in ((360, 360, 34, 170), (1710, 420, 26, 150), (1680, 1660, 38, 150), (380, 1640, 24, 130)):
        draw.polygon(hex_points(sx, sy, r), fill=rgba("#f6d27a", alpha))
        draw.polygon(hex_points(sx, sy, r * 0.48), fill=rgba("#16283f", int(alpha)))

    # Блик сверху для объёма.
    shine = Image.new("RGBA", (S, S), (0, 0, 0, 0))
    ImageDraw.Draw(shine).ellipse([160, -420, S - 160, 480], fill=(255, 255, 255, 14))
    shine = shine.filter(ImageFilter.GaussianBlur(30))
    shine.putalpha(ImageChops.multiply(shine.getchannel("A"), bg_mask))
    img.alpha_composite(shine)

    return img.resize((OUT, OUT), Image.LANCZOS)


def main():
    os.makedirs(ASSETS, exist_ok=True)
    os.makedirs(PUBLIC, exist_ok=True)
    icon = build_master()
    png_path = os.path.join(ASSETS, "app-icon.png")
    icon.save(png_path, "PNG", optimize=True)
    # Многоразмерный ICO (Pillow сам соберёт PNG-фреймы для 256 и DIB для меньших).
    ico_path = os.path.join(ASSETS, "app-icon.ico")
    icon.save(ico_path, format="ICO", sizes=[(256, 256), (128, 128), (64, 64), (48, 48), (32, 32), (16, 16)])
    # Копия для интерфейса (favicon / стартовый экран).
    icon.resize((512, 512), Image.LANCZOS).save(os.path.join(PUBLIC, "app-icon.png"), "PNG", optimize=True)
    print("saved", png_path, ico_path)


if __name__ == "__main__":
    main()
