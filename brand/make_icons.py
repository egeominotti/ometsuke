"""Ometsuke icon set: 24 px grid, 1.5 px stroke, square ends and mitred corners, built from squares, diamonds and bars.

Usage: python3 make_icons.py <icons folder> <specimen folder> <contact sheet file>
"""
import os
import sys

ICONS = {
    # navigation
    "watch": "M4 4h16v16H4zM7 12l5-4 5 4-5 4zM11 11h2v2h-2z",
    "ledger": "M7 3v18M4 6h3M4 12h3M4 18h3M10 6h10M10 12h10M10 18h6",
    "lineage": "M4 3h7v4H4zM7 7v11h5M7 11h5M12 9h8v4h-8zM12 16h8v4h-8z",
    "decision": "M12 2l10 10-10 10L2 12zM9 9h6v6H9z",
    "route": "M5 3l2 2-2 2-2-2zM5 7v5h5M12 10l2 2-2 2-2-2zM14 12h5v3M19 15l2 2-2 2-2-2z",
    "policy": "M12 3l8 4.5v9L12 21l-8-4.5v-9zM4 7.5l8 4.5 8-4.5M12 12v9",
    "record": "M5 3h14v18H5zM8 7h8M8 11h8M13 14h4v4h-4z",
    "health": "M3 5h18v14H3zM6 12h3l2-4 3 8 2-4h2",
    "settings": "M4 7h9M17 7h3M13 5h4v4h-4zM4 17h3M11 17h9M7 15h4v4H7z",
    # actions
    "kill": "M4 4h16v16H4zM8 8l8 8M16 8l-8 8",
    "isolate": "M9 9h6v6H9zM3 8V3h5M16 3h5v5M21 16v5h-5M8 21H3v-5",
    "enforce": "M12 3l8 4.5v9L12 21l-8-4.5v-9zM8 12.5l3 3 5-6",
    "pause": "M8 5v14M16 5v14",
    "resume": "M7 5l12 7-12 7z",
    "filter": "M4 5h16l-6 7v7l-4-2v-5z",
    "search": "M4 4h11v11H4zM15 15l5 5",
    "copy": "M8 8h12v12H8zM4 16V4h12",
    "open": "M10 5H5v14h14v-5M14 5h5v5M19 5l-8 8",
    "next": "M9 6l6 6-6 6",
    # objects
    "inspector": "M3 10l9-5 9 5-9 5zM8 13v6h8v-6M10.5 16h3",
    "container": "M3 7h18v10H3zM7 7v10M11 7v10M15 7v10",
    "host": "M4 5h16v6H4zM4 13h16v6H4zM7 8h2M7 16h2",
    "time": "M4 4h16v16H4zM12 8v4h4",
    "incomplete": "M12 3l9 9-9 9-9-9zM12 8v5M12 15.5v1",
}

INK, NIGHT = "#e9e9ec", "#151619"
ATTRS = 'fill="none" stroke-width="1.5" stroke-linecap="butt" stroke-linejoin="miter"'


def main():
    repo_dir, specimen_dir, sheet = sys.argv[1], sys.argv[2], sys.argv[3]
    os.makedirs(repo_dir, exist_ok=True)
    os.makedirs(specimen_dir, exist_ok=True)
    for name, d in ICONS.items():
        with open(f"{repo_dir}/{name}.svg", "w", encoding="utf-8") as f:
            f.write(f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24" {ATTRS} stroke="currentColor"><path d="{d}"/></svg>\n')
        with open(f"{specimen_dir}/{name}.svg", "w", encoding="utf-8") as f:
            f.write(f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="-12 -12 48 48" width="96" height="96"><rect x="-12" y="-12" width="48" height="48" fill="{NIGHT}"/>'
                    f'<path d="{d}" {ATTRS} stroke="{INK}"/></svg>\n')
    cols = 8
    rows = -(-len(ICONS) // cols)
    cell = 64
    body = [f'<rect width="{cols * cell}" height="{rows * cell}" fill="{NIGHT}"/>']
    for i, d in enumerate(ICONS.values()):
        x, y = (i % cols) * cell + 20, (i // cols) * cell + 20
        body.append(f'<path transform="translate({x} {y})" d="{d}" {ATTRS} stroke="{INK}"/>')
    with open(sheet, "w", encoding="utf-8") as f:
        f.write(f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {cols * cell} {cols * cell}" width="{cols * cell}" height="{cols * cell}">' + "".join(body) + "</svg>\n")
    print(len(ICONS), "icons")


if __name__ == "__main__":
    main()
