#!/usr/bin/env python3
"""Generate assets/print.png and assets/demo.gif (PIL only).

Mirrors the real dark-violet fluvial lab UI: header with language pills,
simulation flume with violet water, rain/depth sliders, stat cards and the
hydrograph response curve. Deterministic, offline.
"""
import math
import os

from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(__file__), "..")
ASSETS = os.path.join(ROOT, "assets")

BG = (13, 10, 28)
CARD = (30, 24, 58)
EDGE = (74, 62, 120)
TEXT = (237, 233, 254)
MUTED = (167, 159, 199)
VIOLET = (139, 92, 246)
LILAC = (196, 181, 253)
BLUE = (56, 189, 248)
PINK = (244, 114, 182)


def font(size, bold=False):
    names = [
        "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold
        else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
        "/usr/share/fonts/truetype/liberation/LiberationSans-Bold.ttf" if bold
        else "/usr/share/fonts/truetype/liberation/LiberationSans-Regular.ttf",
    ]
    for name in names:
        if os.path.exists(name):
            return ImageFont.truetype(name, size)
    return ImageFont.load_default()


def rounded(d, box, radius, fill, outline=None, width=1):
    d.rounded_rectangle(box, radius=radius, fill=fill, outline=outline, width=width)


def draw_scene(water_ratio, rain_mm, peak_label):
    W, H = 1200, 760
    img = Image.new("RGB", (W, H), BG)
    d = ImageDraw.Draw(img, "RGBA")
    for i in range(260):  # violet glow top-right
        d.ellipse([W - 420 + i, -320 + i, W + 160 - i, 260 - i], fill=(59, 42, 110, 2))
    rounded(d, [36, 30, 96, 90], 16, VIOLET)
    d.text((42, 49), "1004", font=font(17, True), fill=(255, 255, 255))
    d.text((112, 30), "River Lab", font=font(36, True), fill=TEXT)
    d.text((112, 74), "Dial the rain, watch the flume answer.", font=font(17), fill=MUTED)
    rounded(d, [952, 34, 1164, 80], 23, CARD, EDGE)
    for i, lang in enumerate(["EN", "PT", "ES"]):
        x = 966 + i * 66
        if i == 0:
            rounded(d, [x - 8, 41, x + 48, 73], 16, VIOLET)
        d.text((x + 4, 48), lang, font=font(16, True), fill=TEXT)

    # Flume card (hero)
    rounded(d, [36, 118, 700, 470], 22, CARD, EDGE)
    d.text((60, 140), "SIMULATION FLUME", font=font(15, True), fill=LILAC)
    fx0, fy0, fx1, fy1 = 60, 176, 676, 372
    rounded(d, [fx0, fy0, fx1, fy1], 16, (18, 14, 40), EDGE)
    if rain_mm > 0:
        n = int(rain_mm)
        for i in range(n):
            x = fx0 + 14 + (i * 53) % (fx1 - fx0 - 28)
            y = fy0 + 10 + (i * 37) % 110
            d.line([x, y, x - 6, y + 22], fill=(147, 197, 253, 130), width=2)
    wl = fy1 - int((fy1 - fy0) * water_ratio)
    d.polygon([(fx0 + 70, fy1), (fx0 + 70, wl + 14), (fx1 - 70, wl + 14), (fx1 - 70, fy1)],
              fill=(109, 40, 217, 190))
    wave = [(fx0 + 70 + i * 8, wl + 10 + 6 * math.sin(i / 3.2)) for i in range(61)]
    d.line(wave, fill=LILAC, width=5)
    d.polygon([(fx0, fy1), (fx0, fy0 + 90), (fx0 + 96, fy1)], fill=(60, 46, 112))
    d.polygon([(fx1, fy1), (fx1, fy0 + 90), (fx1 - 96, fy1)], fill=(60, 46, 112))
    gauge_y = fy1 - int((fy1 - fy0) * 0.78)
    d.line([fx1 - 118, fy1, fx1 - 118, gauge_y - 26], fill=PINK, width=3)
    d.text((fx1 - 212, gauge_y - 30), "bankfull", font=font(14), fill=(249, 168, 212))
    # sliders
    for j, (label, val, frac) in enumerate([
            ("Rainfall", f"{rain_mm:.0f} mm", rain_mm / 160),
            ("Base depth", "1.8 m", 0.42)]):
        y = 398 + j * 38
        d.text((60, y), label, font=font(15), fill=MUTED)
        d.text((610, y), val, font=font(15, True), fill=TEXT)
        rounded(d, [60, y + 24, 676, y + 30], 3, (52, 44, 92))
        rounded(d, [60, y + 24, 60 + int(616 * frac), y + 30], 3, VIOLET)

    # Stat cards
    stats = [("Velocity (m/s)", "1.38"), ("Base Q (m3/s)", "29.7"),
             ("Peak Q (m3/s)", peak_label), ("Flood risk", "high" if rain_mm >= 40 else "moderate")]
    for i, (label, val) in enumerate(stats):
        x = 724 + (i % 2) * 222
        y = 118 + (i // 2) * 182
        rounded(d, [x, y, x + 206, y + 166], 22, CARD, EDGE)
        d.text((x + 22, y + 34), val, font=font(40, True), fill=PINK if i >= 2 else LILAC)
        d.text((x + 22, y + 96), label, font=font(15), fill=MUTED)

    # Hydrograph card
    rounded(d, [36, 492, 1164, 724], 22, CARD, EDGE)
    d.text((60, 514), "RESPONSE CURVE - HYDROGRAPH OVER 24 H", font=font(15, True), fill=LILAC)
    gx0, gy0, gx1, gy1 = 84, 552, 1128, 688
    for i in range(5):
        y = gy0 + (gy1 - gy0) * i / 4
        d.line([gx0, y, gx1, y], fill=(52, 44, 92), width=1)
    base, qp, tp = 29.7, 0.208 * 18 * (rain_mm * 0.35) / 4.6, 4.6
    maxq = (base + qp) * 1.15 or 1
    pts = []
    for h in range(49):
        t = h / 2
        q = base + (qp * (t / tp) ** 2 * math.exp(2 * (1 - t / tp)) if t > 0 else 0)
        pts.append((gx0 + (gx1 - gx0) * t / 24, gy1 - (gy1 - gy0) * q / maxq))
    d.polygon(pts + [(gx1, gy1), (gx0, gy1)], fill=(139, 92, 246, 60))
    d.line(pts, fill=LILAC, width=5, joint="curve")
    for h in (0, 6, 12, 18, 24):
        d.text((gx0 + (gx1 - gx0) * h / 24 - 12, gy1 + 8), f"{h}h", font=font(14), fill=MUTED)
    return img


def main():
    os.makedirs(ASSETS, exist_ok=True)
    draw_scene(0.68, 45, "42.4").save(os.path.join(ASSETS, "print.png"))
    frames = []
    steps = [(0, "29.7"), (15, "33.9"), (45, "42.4"), (80, "52.3"), (110, "60.8"), (110, "60.8"), (45, "42.4")]
    for rain, peak in steps:
        ratio = 0.42 + 0.0042 * rain
        frames.append(draw_scene(min(ratio, 0.9), rain, peak).resize((800, 507)))
    frames[0].save(os.path.join(ASSETS, "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=650, loop=0)
    print("wrote assets/print.png and assets/demo.gif")


if __name__ == "__main__":
    main()
