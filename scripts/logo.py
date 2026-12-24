#!/usr/bin/env python3
"""Generate the service's brand files from one definition.

Every file that shows the service's face is written here and committed under
internal/brand/assets/:

    mark.svg              the mark: the ink tile with the service's initial
    favicon.svg           the tab icon: a larger crop of the same letter
    icon-192.png, icon-512.png
                          app icons on the rounded tile
    icon-maskable-192.png, icon-maskable-512.png
                          full-bleed app icons for launchers that mask
    apple-touch-icon.png  180 px full-bleed (iOS masks square icons itself)
    logo.svg, logo-light.svg
                          lockups, the mark beside the name, for dark and
                          for light surfaces
    manifest.webmanifest
                          the web app manifest, its icon list derived here

The name is the service's identity, `Name` in internal/app/service.go, so a
renamed service regenerates its whole brand with one command. Its initial
stands on the tile. The wordmark is that font's Bold, outlined, so a lockup
never needs the webfont.

    nix run .#logo              regenerate and overwrite the committed files
    nix run .#logo -- --check   exit 1 when a committed file differs

To change the mark, edit the geometry block below (the tile's ink, the
letter's gradient, the two letter heights) and run `nix run .#logo`. The Nix
app supplies the toolchain (python3 with fontTools, rsvg-convert and the
font file); run it by hand with --font and --rsvg naming the two.
"""

from __future__ import annotations

import argparse
import json
import re
import subprocess
import sys
import tempfile
from pathlib import Path
from xml.sax.saxutils import escape

REPO = Path(__file__).resolve().parent.parent
OUT_DIR = REPO / "internal" / "brand" / "assets"
NAME_SOURCE = REPO / "internal" / "app" / "service.go"
NAME_PATTERN = r'^\s*Name\s*=\s*"([^"]+)"'

TITLE_ID = "brand-title"
LOCKUP_TITLE_ID = "brand-lockup-title"
GRADIENT_ID = "brand-gradient"

# The geometry, in units of the 96-unit tile. An adopter's own mark is a
# change here: the tile's ink, the letter's gradient, the two letter heights.
TILE = 96
RADIUS = 22
INK = "#0f172a"
LETTER_TOP = "#f8fafc"
LETTER_BOTTOM = "#cbd5e1"
LETTER_HEIGHT = 44
FAVICON_RADIUS = 14
FAVICON_LETTER_HEIGHT = 58
SAFE_ZONE_SCALE = 0.74
HAIRLINE_OPACITY = "0.08"
HAIRLINE_WIDTH = 1.5

WORD_SIZE = 48
WORD_GAP = 24
WORD_PAD_RIGHT = 10
WORD_DARK = "#e2e8f0"
WORD_LIGHT = "#0f172a"

SHORT_NAME_LIMIT = 12

RASTERS = {
    "icon-192.png": ("tile", 192),
    "icon-512.png": ("tile", 512),
    "icon-maskable-192.png": ("full-bleed", 192),
    "icon-maskable-512.png": ("full-bleed", 512),
    "apple-touch-icon.png": ("full-bleed", 180),
}
MANIFEST_ICONS = (
    ("icon-192.png", "192x192", ""),
    ("icon-512.png", "512x512", ""),
    ("icon-maskable-192.png", "192x192", "maskable"),
    ("icon-maskable-512.png", "512x512", "maskable"),
    ("mark.svg", "any", ""),
)


def n(value: float) -> str:
    text = f"{value:.3f}".rstrip("0").rstrip(".")
    return "0" if text in {"-0", ""} else text


def tidy(path_data: str) -> str:
    def fix(match: re.Match[str]) -> str:
        value = round(float(match.group(0)), 2)
        text = f"{value:.2f}".rstrip("0").rstrip(".")
        return "0" if text in {"-0", ""} else text

    return re.sub(r"-?\d+\.\d+", fix, path_data)


def service_name(source: Path, override: str | None) -> str:
    if override:
        return override

    match = re.search(NAME_PATTERN, source.read_text(encoding="utf-8"), re.MULTILINE)
    if not match:
        sys.exit(f'no `Name = "..."` constant in {source}; pass --name')

    return match.group(1)


def open_font(font: str):
    """The font's face and its glyph set."""
    from fontTools.ttLib import TTFont

    face = TTFont(font)

    return face, face.getGlyphSet()


def glyph_of(face, glyphs, char: str):
    cmap = face.getBestCmap()
    if ord(char) not in cmap:
        sys.exit(f"the font has no glyph for {char!r}; pick another --font")

    return glyphs[cmap[ord(char)]]


def letter_markup(font: str, letter: str, height: float) -> str:
    """The letter as one path, its outline `height` units tall and centered
    on the tile."""
    from fontTools.pens.boundsPen import BoundsPen
    from fontTools.pens.svgPathPen import SVGPathPen
    from fontTools.pens.transformPen import TransformPen

    face, glyphs = open_font(font)
    glyph = glyph_of(face, glyphs, letter)
    bounds = BoundsPen(glyphs)
    glyph.draw(bounds)
    if bounds.bounds is None:
        sys.exit(f"the glyph {letter!r} has no outline")
    x_min, y_min, x_max, y_max = bounds.bounds
    if y_max == y_min:
        sys.exit(
            f"the glyph {letter!r} has no height to scale; use another initial (--name)"
        )

    scale = height / (y_max - y_min)
    pen = SVGPathPen(glyphs)
    glyph.draw(TransformPen(pen, (scale, 0, 0, -scale, -x_min * scale, y_max * scale)))
    width = (x_max - x_min) * scale

    return (
        f'<g transform="translate({n((TILE - width) / 2)} {n((TILE - height) / 2)})">'
        f'<path d="{tidy(pen.getCommands())}"/></g>'
    )


def wordmark_path(font: str, text: str, size: float, x: float) -> tuple[str, float]:
    """The wordmark as one path at `size`: it starts at x and stands on a
    baseline of 0. Returns the path and the cursor after the last glyph."""
    from fontTools.pens.svgPathPen import SVGPathPen
    from fontTools.pens.transformPen import TransformPen

    face, glyphs = open_font(font)
    scale = size / face["head"].unitsPerEm
    outlines: list[str] = []
    cursor = x
    for char in text:
        glyph = glyph_of(face, glyphs, char)
        pen = SVGPathPen(glyphs)
        glyph.draw(TransformPen(pen, (scale, 0, 0, -scale, cursor, 0)))
        outlines.append(pen.getCommands())
        cursor += glyph.width * scale

    return tidy(" ".join(outlines)), cursor


def wordmark_baseline(font: str, text: str, size: float) -> str:
    """The baseline that centers the text's body on the tile. The body is its
    cap or x-height band; descenders stay out of the measure, so a name like
    "app" does not sit high."""
    from fontTools.pens.boundsPen import BoundsPen

    face, glyphs = open_font(font)
    scale = size / face["head"].unitsPerEm
    top = 0.0
    for char in text:
        bounds = BoundsPen(glyphs)
        glyph_of(face, glyphs, char).draw(bounds)
        if bounds.bounds:
            top = max(top, bounds.bounds[3])
    cap_height = getattr(face["OS/2"], "sCapHeight", 0) or top

    return n(TILE / 2 + min(top, cap_height) * scale / 2)


def document(name: str, width: float, height: float, title_id: str, body: str) -> str:
    w, h = n(width), n(height)

    return (
        f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {w} {h}" width="{w}" height="{h}" '
        f'role="img" aria-labelledby="{title_id}">\n'
        f'  <title id="{title_id}">{escape(name)}</title>\n'
        "  <defs>\n"
        f'    <linearGradient id="{GRADIENT_ID}" x1="0" y1="0" x2="0" y2="1">\n'
        f'      <stop offset="0" stop-color="{LETTER_TOP}"/>\n'
        f'      <stop offset="1" stop-color="{LETTER_BOTTOM}"/>\n'
        "    </linearGradient>\n"
        "  </defs>\n"
        f"{body}"
        "</svg>\n"
    )


def letter(font: str, name: str, height: float) -> str:
    return f'<g fill="url(#{GRADIENT_ID})">{letter_markup(font, name[0].upper(), height)}</g>'


def tile_body(glyph: str, radius: float, hairline: bool) -> str:
    if radius <= 0:
        return f'  <rect width="{TILE}" height="{TILE}" fill="{INK}"/>\n  {glyph}\n'
    if not hairline:
        return f'  <rect width="{TILE}" height="{TILE}" rx="{n(radius)}" fill="{INK}"/>\n  {glyph}\n'

    inset = HAIRLINE_WIDTH / 2
    edge = (
        f'  <rect x="{n(inset)}" y="{n(inset)}" width="{n(TILE - HAIRLINE_WIDTH)}" '
        f'height="{n(TILE - HAIRLINE_WIDTH)}" rx="{n(radius - inset)}" '
        f'fill="none" stroke="#ffffff" stroke-opacity="{HAIRLINE_OPACITY}" stroke-width="{n(HAIRLINE_WIDTH)}"/>\n'
    )

    return f'  <rect width="{TILE}" height="{TILE}" rx="{n(radius)}" fill="{INK}"/>\n{edge}  {glyph}\n'


def scaled(glyph: str, factor: float) -> str:
    shift = n((1 - factor) * TILE / 2)

    return f'<g transform="translate({shift} {shift}) scale({n(factor)})">{glyph}</g>'


def mark_svg(font: str, name: str, variant: str) -> str:
    if variant == "favicon":
        body = tile_body(
            letter(font, name, FAVICON_LETTER_HEIGHT), FAVICON_RADIUS, False
        )

        return document(name, TILE, TILE, TITLE_ID, body)
    if variant == "full-bleed":
        glyph = scaled(letter(font, name, LETTER_HEIGHT), SAFE_ZONE_SCALE)

        return document(name, TILE, TILE, TITLE_ID, tile_body(glyph, 0, False))

    return document(
        name,
        TILE,
        TILE,
        TITLE_ID,
        tile_body(letter(font, name, LETTER_HEIGHT), RADIUS, True),
    )


def lockup_svg(font: str, name: str, word_color: str) -> str:
    baseline = wordmark_baseline(font, name, WORD_SIZE)
    outline, cursor = wordmark_path(font, name, WORD_SIZE, TILE + WORD_GAP)
    word = f'  <g transform="translate(0 {baseline})"><path d="{outline}" fill="{word_color}"/></g>\n'
    body = tile_body(letter(font, name, LETTER_HEIGHT), RADIUS, True) + word

    return document(name, cursor + WORD_PAD_RIGHT, TILE, LOCKUP_TITLE_ID, body)


def manifest(name: str) -> str:
    icons = []
    for src, sizes, purpose in MANIFEST_ICONS:
        icon = {
            "src": f"/{src}",
            "sizes": sizes,
            "type": "image/svg+xml" if src.endswith(".svg") else "image/png",
        }
        if purpose:
            icon["purpose"] = purpose
        icons.append(icon)

    return (
        json.dumps(
            {
                "id": "/",
                "name": name,
                "short_name": name[:SHORT_NAME_LIMIT],
                "lang": "en",
                "start_url": "/",
                "scope": "/",
                "display": "standalone",
                "background_color": INK,
                "theme_color": INK,
                "icons": icons,
            },
            indent=2,
        )
        + "\n"
    )


def rasterize(svg: str, size: int, out: Path, rsvg: str) -> None:
    subprocess.run(
        [
            rsvg,
            "--width",
            str(size),
            "--height",
            str(size),
            "--format",
            "png",
            "--output",
            str(out),
        ],
        input=svg.encode("utf-8"),
        check=True,
    )


def generate(out: Path, name: str, font: str, rsvg: str) -> None:
    out.mkdir(parents=True, exist_ok=True)
    files = {
        "mark.svg": mark_svg(font, name, "tile"),
        "favicon.svg": mark_svg(font, name, "favicon"),
        "logo.svg": lockup_svg(font, name, WORD_DARK),
        "logo-light.svg": lockup_svg(font, name, WORD_LIGHT),
        "manifest.webmanifest": manifest(name),
    }
    for file_name, content in files.items():
        (out / file_name).write_text(content, encoding="utf-8")
    for file_name, (variant, size) in RASTERS.items():
        rasterize(mark_svg(font, name, variant), size, out / file_name, rsvg)


def drift(committed: Path, fresh: Path) -> list[str]:
    problems = []
    for name in sorted(path.name for path in fresh.iterdir()):
        target = committed / name
        if not target.exists():
            problems.append(f"{name}: missing (run `nix run .#logo`)")
        elif target.read_bytes() != (fresh / name).read_bytes():
            problems.append(
                f"{name}: differs from the generator (run `nix run .#logo`)"
            )

    return problems


def main() -> int:
    parser = argparse.ArgumentParser(
        description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter
    )
    parser.add_argument(
        "--out",
        type=Path,
        default=OUT_DIR,
        help="the directory the files are written to",
    )
    parser.add_argument("--font", required=True, help="path to the wordmark font (ttf)")
    parser.add_argument(
        "--rsvg", default="rsvg-convert", help="the rsvg-convert binary"
    )
    parser.add_argument(
        "--name-source",
        type=Path,
        default=NAME_SOURCE,
        help="the Go file that holds the Name constant",
    )
    parser.add_argument(
        "--name", help="the service's name, instead of reading --name-source"
    )
    parser.add_argument(
        "--check",
        action="store_true",
        help="compare the committed files instead of writing",
    )
    args = parser.parse_args()

    name = service_name(args.name_source, args.name).strip()
    if not name:
        sys.exit("the service name is empty")

    if not args.check:
        generate(args.out, name, args.font, args.rsvg)
        print(f"wrote the brand files for {name!r} to {args.out}")

        return 0

    with tempfile.TemporaryDirectory() as scratch:
        fresh = Path(scratch)
        generate(fresh, name, args.font, args.rsvg)
        problems = drift(args.out, fresh)
    for problem in problems:
        print(problem, file=sys.stderr)

    return 1 if problems else 0


if __name__ == "__main__":
    sys.exit(main())
