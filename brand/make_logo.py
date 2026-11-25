"""Ometsuke identity, flat woodblock style: an isometric inspector under a lacquer hat, in front of the moon.

Usage: python3 make_logo.py <output folder> <folder holding NotoSansJP.ttf>

Flat inks with a dark keyline; no gradients, glows or filters. Writes icon, mark, wordmark and lockup SVGs.
"""
import math
import sys

C30 = math.cos(math.radians(30))
U = 17.0
OX, OY = 256.0, 392.0

NIGHT, MOON, PAPER_INK, KEY = "#151619", "#f2d98a", "#f1ead8", "#0a0a0c"
# (top, left = front face +y, right = side face +x)
HAKAMA = ("#8f8cab", "#7a7799", "#5c5a78")
HAORI = ("#3a4ba3", "#2a3a8c", "#1c2867")
PAPER = ("#fbf6e6", "#f1ead8", "#d6ccb2")
LACQUER = ("#2c2e52", "#1c1d3a", "#121326")
VERM = ("#f27a52", "#e8542a", "#b83f1c")
GOLD = ("#f7d27a", "#f2b84b", "#c08a24")
WOOD = ("#a98a63", "#8a6f4d", "#63503a")
SLAB = ("#2a2b30", "#1f2023", "#17181b")

out = []


def P(x, y, z):
    return (OX + (x - y) * C30 * U, OY + (x + y) * 0.5 * U - z * U)


def poly(pts3, fill, key=True):
    d = " ".join(f"{px:.1f},{py:.1f}" for px, py in (P(*p) for p in pts3))
    stroke = f' stroke="{KEY}" stroke-width="1.6" stroke-linejoin="round"' if key else ""
    out.append(f'<polygon points="{d}" fill="{fill}"{stroke}/>')


def top(x0, x1, y0, y1, z, fill, key=True):
    poly([(x0, y0, z), (x1, y0, z), (x1, y1, z), (x0, y1, z)], fill, key)


def front(x0, x1, z0, z1, y, fill, key=True):
    poly([(x0, y, z0), (x1, y, z0), (x1, y, z1), (x0, y, z1)], fill, key)


def side(y0, y1, z0, z1, x, fill, key=True):
    poly([(x, y0, z0), (x, y1, z0), (x, y1, z1), (x, y0, z1)], fill, key)


def box(x0, x1, y0, y1, z0, z1, pal):
    side(y0, y1, z0, z1, x1, pal[2])
    front(x0, x1, z0, z1, y1, pal[1])
    top(x0, x1, y0, y1, z1, pal[0])


def figure():
    # ground: one four-sided stone
    R = 5.0
    side(-R, R, -0.7, 0, R, SLAB[2])
    front(-R, R, -0.7, 0, R, SLAB[1])
    top(-R, R, -R, R, 0, SLAB[0])

    # tabi
    box(-1.9, -0.5, -0.6, 1.9, 0, 0.6, PAPER)
    box(0.5, 1.9, -0.6, 1.9, 0, 0.6, PAPER)

    # far sleeve (drawn first), hakama with pleats, obi
    box(-4.3, -2.7, -1.1, 1.1, 6.2, 9.2, HAORI)
    box(-2.6, 2.6, -1.2, 1.2, 0.6, 5.2, HAKAMA)
    for x in (-1.56, -0.52, 0.52, 1.56):
        front(x - 0.05, x + 0.05, 0.6, 5.0, 1.2, HAKAMA[2], key=False)
    box(-2.5, 2.5, -1.3, 1.3, 5.2, 5.8, VERM)

    # haori, collar, two crests
    box(-2.7, 2.7, -1.4, 1.4, 5.8, 9.4, HAORI)
    poly([(-0.95, 1.4, 9.4), (0.95, 1.4, 9.4), (0.28, 1.4, 5.8), (-0.28, 1.4, 5.8)], PAPER[1])
    for cx in (-1.75, 1.75):
        poly([(cx, 1.4, 8.05), (cx + 0.4, 1.4, 8.45), (cx, 1.4, 8.85), (cx - 0.4, 1.4, 8.45)], PAPER[0], key=False)

    # katana: scabbard behind the near sleeve, guard and wrapped grip in front
    box(2.9, 3.3, -4.6, 0.8, 5.3, 5.7, LACQUER)
    box(2.7, 4.3, -1.1, 1.1, 6.2, 9.2, HAORI)
    poly([(4.3, 0.0, 7.85), (4.3, 0.36, 8.21), (4.3, 0.0, 8.57), (4.3, -0.36, 8.21)], PAPER[0], key=False)
    box(3.0, 4.0, -0.5, 0.6, 5.7, 6.2, PAPER)                      # hand resting on the grip
    box(2.72, 3.48, 0.8, 1.02, 5.12, 5.88, GOLD)
    box(2.9, 3.3, 1.02, 2.7, 5.3, 5.7, PAPER)
    for y in (1.3, 1.86, 2.42):
        poly([(3.3, y, 5.32), (3.3, y + 0.2, 5.5), (3.3, y, 5.68), (3.3, y - 0.2, 5.5)], LACQUER[1], key=False)

    # head, eyes under the brim
    box(-1.3, 1.3, -1.2, 1.2, 9.4, 11.6, PAPER)
    for x0, x1 in ((-0.95, -0.3), (0.3, 0.95)):
        front(x0, x1, 10.3, 10.52, 1.2, KEY, key=False)

    # lacquer hat: a low four-sided pyramid, gold edge and crest
    r, zb, za = 2.9, 12.95, 14.3
    apex = (0, 0, za)
    poly([apex, (-r, -r, zb), (r, -r, zb)], "#34365c")
    poly([apex, (-r, -r, zb), (-r, r, zb)], "#2b2d50")
    poly([apex, (r, -r, zb), (r, r, zb)], LACQUER[2])
    poly([apex, (-r, r, zb), (r, r, zb)], LACQUER[1])
    e = " ".join(f"{px:.1f},{py:.1f}" for px, py in (P(-r, r, zb), P(r, r, zb), P(r, -r, zb)))
    out.append(f'<polyline points="{e}" fill="none" stroke="{GOLD[1]}" stroke-width="2.4" stroke-linejoin="round" stroke-linecap="round"/>')
    

    # naginata held by the far hand
    box(-4.6, -4.2, 1.4, 1.8, 0, 7.0, WOOD)
    box(-4.75, -3.5, 1.1, 1.95, 7.0, 7.7, PAPER)
    box(-4.6, -4.2, 1.4, 1.8, 7.7, 15.2, WOOD)
    box(-4.7, -4.1, 1.3, 1.9, 15.2, 15.7, VERM)
    tip = (-4.4, 1.6, 19.6)
    poly([(-4.2, 1.35, 15.7), (-4.2, 1.85, 15.7), (-4.2, 1.85, 18.2), tip, (-4.2, 1.35, 18.2)], PAPER[2])
    poly([(-4.6, 1.85, 15.7), (-4.2, 1.85, 15.7), (-4.2, 1.85, 18.2), tip, (-4.6, 1.85, 18.2)], PAPER[0])


def scene():
    """Night ground, flat moon with two mist bands, then the figure. 512 x 512."""
    out.append(f'<rect width="512" height="512" fill="{NIGHT}"/>')
    out.append(f'<circle cx="256" cy="196" r="152" fill="{MOON}"/>')
    out.append(f'<rect x="92" y="262" width="222" height="11" rx="5.5" fill="{NIGHT}"/>')
    out.append(f'<rect x="230" y="288" width="232" height="9" rx="4.5" fill="{NIGHT}"/>')
    figure()


def stroke_word(x, y, h, color):
    """Custom squared letterforms for 'ometsuke', drawn as strokes on a 60-unit-high grid."""
    k = h / 60.0
    glyphs = [
        (32, "M3 23H29V57H3Z"),                         # o
        (48, "M3 60V23H45V60M24 23V60"),                # m
        (32, "M3 40H29V23H3V57H29"),                    # e
        (28, "M10 6V57H27M0 23H27"),                    # t
        (32, "M29 23H3V40H29V57H3"),                    # s
        (32, "M3 20V57H29V20"),                         # u
        (32, "M3 2V60M28 21L7 41M13 35L29 60"),         # k
        (32, "M3 40H29V23H3V57H29"),                    # e
    ]
    parts, cur = [], 0.0
    for w, d in glyphs:
        parts.append(f'<path transform="translate({cur:.1f} 0)" d="{d}"/>')
        cur += w + 11
    width = (cur - 11) * k
    g = (f'<g transform="translate({x:.1f} {y:.1f}) scale({k:.4f})" fill="none" stroke="{color}" '
         f'stroke-width="6" stroke-linejoin="miter" stroke-linecap="butt">' + "".join(parts) + "</g>")
    return g, width


def kanji_path(font_file, text, x, y, size, spacing):
    from fontTools.pens.svgPathPen import SVGPathPen
    from fontTools.pens.transformPen import TransformPen
    from fontTools.ttLib import TTFont
    font = TTFont(font_file)
    glyphs = font.getGlyphSet(location={"wght": 500})
    cmap = font.getBestCmap()
    k = size / font["head"].unitsPerEm
    pen = SVGPathPen(glyphs, ntos=lambda v: f"{v:.2f}".rstrip("0").rstrip("."))
    cur = x
    for ch in text:
        g = glyphs[cmap[ord(ch)]]
        g.draw(TransformPen(pen, (k, 0, 0, -k, cur, y)))
        cur += g.width * k + spacing
    return pen.getCommands()


def svg(view, w, h, body, title, desc):
    return (f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="{view}" width="{w}" height="{h}" role="img" aria-labelledby="t d">\n'
            f'  <title id="t">{title}</title>\n  <desc id="d">{desc}</desc>\n  {body}\n</svg>\n')


def main():
    dest, fonts = sys.argv[1], sys.argv[2]
    scene()
    body = "\n  ".join(out)
    frame = f'<rect x="13" y="13" width="486" height="486" fill="none" stroke="{PAPER_INK}" stroke-width="2"/>'
    figure_desc = "An isometric inspector in an indigo coat and a black lacquer hat, holding a naginata, in front of a full moon."

    with open(f"{dest}/ometsuke-icon.svg", "w", encoding="utf-8") as f:
        f.write(svg("0 0 512 512", 512, 512, body + "\n  " + frame, "Ometsuke", figure_desc))

    mark = (f'<svg x="0" y="0" width="512" height="512" viewBox="141 84 230 230">{body}</svg>\n  '
            f'<rect x="16" y="16" width="480" height="480" fill="none" stroke="{PAPER_INK}" stroke-width="4"/>')
    with open(f"{dest}/ometsuke-mark.svg", "w", encoding="utf-8") as f:
        f.write(svg("0 0 512 512", 512, 512, mark, "Ometsuke",
                    "The inspector's head and shoulders under a black lacquer hat, in front of the moon."))

    word, width = stroke_word(0, 0, 60, PAPER_INK)
    with open(f"{dest}/ometsuke-wordmark.svg", "w", encoding="utf-8") as f:
        f.write(svg(f"-8 -8 {width + 16:.0f} 76", f"{width + 16:.0f}", 76,
                    f'<rect x="-8" y="-8" width="{width + 16:.0f}" height="76" fill="{NIGHT}"/>\n  ' + word,
                    "Ometsuke", "The Ometsuke wordmark in squared custom letterforms."))

    word, width = stroke_word(356, 104, 88, PAPER_INK)
    kanji = kanji_path(f"{fonts}/NotoSansJP.ttf", "大目付", 358, 250, 30, 18)
    lock = (f'<rect width="1000" height="320" fill="{NIGHT}"/>\n  '
            f'<svg x="32" y="32" width="256" height="256" viewBox="0 0 512 512">{body}\n  {frame}</svg>\n  '
            f'{word}\n  <path d="{kanji}" fill="#a3a4ab"/>')
    print(f"wordmark ends at x={356 + width:.0f} of 1000")
    with open(f"{dest}/ometsuke-lockup.svg", "w", encoding="utf-8") as f:
        f.write(svg("0 0 1000 320", 1000, 320, lock, "Ometsuke", "The Ometsuke wordmark beside the inspector in front of the moon."))
    print("written", len(out), "shapes")


if __name__ == "__main__":
    main()
