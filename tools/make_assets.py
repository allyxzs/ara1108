#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic).

Reflects the real UI: dark premium dashboard, minimalist coral/dark-pink
bowl inside a timer ring, timed steps on the side.
"""
import math
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
CORAL = (251, 113, 133)
ROSE = (244, 63, 94)
DARKPINK = (159, 18, 57)
CREAM = (255, 241, 242)


def font(size, bold=False):
    p = ("/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold
         else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf")
    if os.path.exists(p):
        return ImageFont.truetype(p, size)
    return ImageFont.load_default()


def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (23, 6, 14))
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        d.line([(0, y), (W, y)], fill=(23 + int(14 * y / H), 6 + int(4 * y / H), 14 + int(10 * y / H)))
    d.ellipse([-180, -220, 420, 320], fill=DARKPINK + (70,))
    d.ellipse([820, 420, 1360, 900], fill=ROSE + (45,))
    # top bar
    d.rounded_rectangle([48, 36, 620, 92], 28, fill=(255, 255, 255, 18), outline=(255, 241, 242, 50))
    d.text((72, 50), "ARA 1108 · Mindful Eating Support", font=font(25, True), fill=CREAM)
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i * 72
        d.rounded_rectangle([x, 36, x + 60, 92], 28, fill=CORAL if i == 0 else (255, 255, 255, 20))
        d.text((x + 16, 52), lab, font=font(20, True), fill=(42, 6, 15) if i == 0 else (255, 228, 230))
    d.text((52, 118), "The mindful bowl · timed steps", font=font(30, True), fill=CREAM)
    # hero panel: bowl + timer ring
    d.rounded_rectangle([48, 180, 560, 690], 32, fill=(255, 255, 255, 16), outline=(255, 241, 242, 50), width=2)
    cx, cy, r = 304, 400, 168
    d.arc([cx - r, cy - r, cx + r, cy + r], 0, 360, fill=(255, 241, 242, 45), width=14)
    sweep = 360 * (0.18 + 0.72 * t)
    d.arc([cx - r, cy - r, cx + r, cy + r], -90, -90 + sweep, fill=ROSE, width=14)
    # steam
    for k, sx in enumerate([cx - 52, cx, cx + 52]):
        pts = [(sx + 10 * math.sin((yy + t * 40 + k * 14) / 16), cy - 66 - yy) for yy in range(0, 74, 6)]
        d.line(pts, fill=(253, 164, 175, 200), width=6)
    # bowl (minimalist semicircle) + rim + foot
    d.pieslice([cx - 118, cy - 96, cx + 118, cy + 96], 0, 180, fill=ROSE)
    d.pieslice([cx - 118, cy - 96, cx + 118, cy + 96], 25, 155, fill=DARKPINK)
    d.ellipse([cx - 118, cy - 17, cx + 118, cy + 17], fill=(255, 228, 230))
    d.ellipse([cx - 88, cy - 12, cx + 88, cy + 12], fill=(253, 164, 175))
    d.rounded_rectangle([cx - 44, cy + 100, cx + 44, cy + 114], 7, fill=DARKPINK)
    # timer text under bowl
    secs = int(180 * (1 - t)) + 12
    label = "%d:%02d" % (secs // 60, secs % 60)
    d.text((cx - 62, cy + 128), label, font=font(54, True), fill=(255, 255, 255))
    d.text((cx - 96, cy + 192), "FIRST BITES, SLOWLY", font=font(19, True), fill=CORAL)
    # side: readiness + steps
    d.rounded_rectangle([592, 180, 1152, 292], 28, fill=(255, 255, 255, 18), outline=(255, 241, 242, 45))
    d.text((622, 198), "READINESS", font=font(19, True), fill=CORAL)
    d.text((622, 226), "72/100", font=font(44, True), fill=(255, 255, 255))
    d.text((830, 240), "gentle adjustments help", font=font(21), fill=(254, 205, 211))
    steps = [("1 · Pause and breathe", "3:05"), ("2 · Observe the food", "3:05"),
             ("3 · First bites, slowly", "6:45"), ("4 · Mid-meal check-in", "4:00"),
             ("5 · Close with gratitude", "3:05")]
    active = min(4, int(t * 5))
    for i, (name, dur) in enumerate(steps):
        y = 316 + i * 74
        fill = (244, 63, 94, 60) if i == active else (255, 255, 255, 14)
        outline = CORAL + (255,) if i == active else (255, 241, 242, 40)
        d.rounded_rectangle([592, y, 1152, y + 62], 20, fill=fill, outline=outline, width=2)
        d.text((622, y + 17), name, font=font(22, i == active), fill=CREAM)
        d.text((1064, y + 17), dur, font=font(22, True), fill=CORAL)
    return img


def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(0.45).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i / 11) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=140, loop=0)
    print("assets ok")


if __name__ == "__main__":
    main()
