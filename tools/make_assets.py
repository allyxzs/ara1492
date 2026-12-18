#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic).

Streetlamp glow audit scene: lamps along a night street, halo size =
wasted upward light, amber accent #fbbf24, mirroring the web UI.
"""
import math
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ACCENT = (251, 191, 36)
LAMPS = [  # name, grade, score, waste share of max
    ("Corner shop sign", "E", 25, 0.45),
    ("Central Ave lamp", "E", 36, 1.00),
    ("Riverside lamp", "C", 62, 0.23),
    ("Porch light", "B", 78, 0.03),
    ("Library flood", "B", 84, 0.12),
    ("Park bollard", "A", 100, 0.01),
]


def font(size, bold=False):
    p = "/usr/share/fonts/truetype/dejavu/DejaVuSans%s.ttf" % ("-Bold" if bold else "")
    return ImageFont.truetype(p, size) if os.path.exists(p) else ImageFont.load_default()


def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (11, 10, 20))
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        k = y / H
        d.line([(0, y), (W, y)], fill=(int(8 + 10 * k), int(8 + 6 * k), int(22 + 10 * k)))
    for i in range(90):  # deterministic stars
        x, y = (i * 137) % W, (i * 71) % 420
        d.ellipse([x, y, x + 3, y + 3], fill=(255, 255, 255, 150))
    d.ellipse([-160, -240, 420, 300], fill=ACCENT + (42,))
    # header pills
    d.rounded_rectangle([48, 36, 640, 92], 28, fill=(255, 255, 255, 16), outline=ACCENT + (110,))
    d.text((72, 50), "ARA 1492 · Light Pollution Action Plan", font=font(25, True), fill=(254, 243, 199))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i * 72
        d.rounded_rectangle([x, 36, x + 60, 92], 28, fill=ACCENT if i == 0 else (255, 255, 255, 20))
        d.text((x + 16, 52), lab, font=font(20, True), fill=(42, 26, 0) if i == 0 else (253, 230, 138))
    d.text((52, 116), "Streetlamp glow audit — halo = wasted upward light", font=font(29, True), fill=(254, 249, 236))
    # street panel
    d.rounded_rectangle([48, 172, 1152, 600], 32, fill=(255, 255, 255, 12), outline=ACCENT + (70,), width=2)
    d.rectangle([64, 470, 1136, 584], fill=(23, 19, 31, 255))
    pulse = 0.9 + 0.1 * math.sin(t * 6.28)
    for i, (name, grade, score, waste) in enumerate(LAMPS):
        cx = 150 + i * 182
        top, ground = 300, 560
        glow = (34 + 92 * waste) * pulse
        for r in range(int(glow), 8, -3):
            a = int(30 * (1 - r / glow) + 4)
            d.ellipse([cx - r, top - r, cx + r, top + r], fill=ACCENT + (a,))
        d.polygon([(cx - 12, top + 8), (cx + 12, top + 8), (cx + 74, ground), (cx - 74, ground)],
                  fill=ACCENT + (int(26 + 44 * waste),))
        d.line([(cx, top + 10), (cx, ground)], fill=(75, 68, 88), width=7)
        d.rounded_rectangle([cx - 24, top - 22, cx + 24, top - 4], 7, fill=(36, 31, 49), outline=ACCENT, width=3)
        d.ellipse([cx - 9, top - 6, cx + 9, top + 12], fill=(253, 230, 138))
        col = (239, 68, 68) if grade == "E" else (251, 191, 36) if grade in "CD" else (52, 211, 153)
        d.text((cx - 52, ground + 12), name[:16], font=font(15, True), fill=(253, 230, 138))
        d.text((cx - 30, 212), "%s · %d" % (grade, score), font=font(24, True), fill=col)
    # KPI strip
    cards = [("MEAN SCORE", "64.3 / 100"), ("WASTED UPWARD", "7,708 lm"), ("PLAN WASTE CUT", "-94.1%")]
    for i, (lab, val) in enumerate(cards):
        x = 48 + i * 376
        d.rounded_rectangle([x, 622, x + 352, 716], 26, fill=(255, 255, 255, 14), outline=ACCENT + (60,))
        d.text((x + 26, 638), lab, font=font(17, True), fill=ACCENT)
        d.text((x + 26, 664), val, font=font(34, True), fill=(255, 255, 255))
    return img


def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(0.35).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i / 11) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=140, loop=0)
    print("assets ok")


if __name__ == "__main__":
    main()
