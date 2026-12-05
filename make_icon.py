import math, sys
from PIL import Image, ImageDraw

def render(size):
    ss = 8
    S = size * ss
    img = Image.new("RGBA", (S, S), (0, 0, 0, 0))
    # vertical gradient rounded square
    grad = Image.new("RGBA", (S, S))
    top, bot = (235, 72, 62), (176, 30, 30)
    gd = ImageDraw.Draw(grad)
    for y in range(S):
        t = y / (S - 1)
        gd.line([(0, y), (S, y)], fill=tuple(int(top[i] + (bot[i] - top[i]) * t) for i in range(3)) + (255,))
    mask = Image.new("L", (S, S), 0)
    pad = 0 if size <= 24 else int(S * 0.03)
    ImageDraw.Draw(mask).rounded_rectangle([pad, pad, S - 1 - pad, S - 1 - pad], radius=int(S * 0.22), fill=255)
    img.paste(grad, (0, 0), mask)

    d = ImageDraw.Draw(img)
    w = S * (0.13 if size <= 16 else 0.11 if size <= 32 else 0.085)
    cx, cy, r = S / 2, S * 0.54, S * 0.25
    white = (255, 255, 255, 255)
    gap = 38
    a0, a1 = -90 + gap, 270 - gap
    d.arc([cx - r, cy - r, cx + r, cy + r], a0, a1, fill=white, width=int(w))
    def cap(angle):
        rr = r - w / 2
        x = cx + rr * math.cos(math.radians(angle)); y = cy + rr * math.sin(math.radians(angle))
        d.ellipse([x - w / 2, y - w / 2, x + w / 2, y + w / 2], fill=white)
    cap(a0); cap(a1)
    x0, y0, y1 = cx, S * 0.19, S * 0.52
    d.rectangle([x0 - w / 2, y0, x0 + w / 2, y1], fill=white)
    d.ellipse([x0 - w / 2, y0 - w / 2, x0 + w / 2, y0 + w / 2], fill=white)
    d.ellipse([x0 - w / 2, y1 - w / 2, x0 + w / 2, y1 + w / 2], fill=white)
    return img.resize((size, size), Image.LANCZOS)

sizes = [16, 20, 24, 32, 40, 48, 64, 128, 256]
imgs = [render(s) for s in sizes]
imgs[-1].save(sys.argv[1], format="ICO", sizes=[(s, s) for s in sizes], append_images=imgs[:-1])
imgs[-1].save(sys.argv[2])
