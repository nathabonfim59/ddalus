"""site.py [outdir]: generate the documentation site's brand files (default: docs/public/brand).

Uses the mark geometry from logo.py, so the site always matches the app icon.

Writes:
  hero-dark.svg / hero-light.svg  the app tile with the mark's nine ridges lighting up one by one,
                                  like the nine touches of an enrollment (CSS animation; with
                                  prefers-reduced-motion the mark is shown fully lit)
  icon-dark.svg / icon-light.svg  the app tiles, for the nav bar
  ../favicon.svg                  the dark tile
  icon-512.png, apple-touch-icon.png, social.png (1280x640 link preview). Needs rsvg-convert.
"""
import pathlib, subprocess, sys

from logo import filled, mark_shapes, rounded_rect, tile_svg

HERE = pathlib.Path(__file__).resolve().parent
DEFAULT_OUT = HERE.parent.parent / "docs" / "public" / "brand"

# Order the ridges light in: the stem walks in, then the inner ridge, then the outer wall.
# Indices are into mark_shapes(): 0-4 outer wall, 5-7 inner ridge, 8 stem.
ORDER = [8, 5, 6, 7, 0, 1, 2, 3, 4]

DARK = dict(bg="#181b22", edge="#2c323f", dim="#313745", lit="#7fc8ff")
LIGHT = dict(bg="#ffffff", edge="#d5dae4", dim="#e3e7ee", lit="#1a5fb4")


def hero_svg(c):
    """The tile with the mark drawn twice: dim ridges under lit ones that fade in one per step."""
    shapes = mark_shapes(k=0.6, t=128 * 0.4)
    step, hold = 0.55, 2.4  # seconds per touch, seconds fully lit before starting over
    total = step * len(ORDER) + hold
    css = [
        ".r{opacity:0}",
    ]
    lit = []
    for n, i in enumerate(ORDER):
        on = (n + 1) * step / total * 100
        off = (total - 0.5) / total * 100
        css.append(f"@keyframes k{n}{{0%,{on - 2:.2f}%{{opacity:0}}{on:.2f}%,{off:.2f}%{{opacity:1}}100%{{opacity:0}}}}")
        css.append(f".k{n}{{animation:k{n} {total:.2f}s ease-out infinite}}")
        lit.append(f'<path class="r k{n}" d="{shapes[i]}" fill="{c["lit"]}"/>')
    css.append("@media (prefers-reduced-motion:reduce){.r{animation:none!important;opacity:1}}")
    return (
        '<svg xmlns="http://www.w3.org/2000/svg" width="400" height="400" viewBox="0 0 256 256">'
        f'<style>{"".join(css)}</style>'
        f'<path d="{rounded_rect(8, 8, 240, 240, 56)}" fill="{c["edge"]}"/>'
        f'<path d="{rounded_rect(9, 9, 238, 238, 55)}" fill="{c["bg"]}"/>'
        f'{filled(shapes, c["dim"])}{"".join(lit)}</svg>'
    )


def social_svg():
    """1280x640 link preview: the tile, the name and one line of what it is."""
    icon = filled(mark_shapes(k=0.75, t=64), "#7fc8ff")
    return (
        '<svg xmlns="http://www.w3.org/2000/svg" width="1280" height="640" viewBox="0 0 1280 640">'
        '<rect width="1280" height="640" fill="#181b22"/>'
        f'<g transform="translate(120 160)"><path d="{rounded_rect(0, 0, 320, 320, 76)}" fill="#0e1014" stroke="#2c323f" stroke-width="2"/>'
        f'{icon}</g>'
        '<text x="520" y="300" font-family="Noto Sans, sans-serif" font-weight="700" font-size="112" fill="#f0f2f7">ddalus</text>'
        '<text x="524" y="372" font-family="Noto Sans, sans-serif" font-size="36" fill="#a4adc2">Fingerprint manager for Linux.</text>'
        '<text x="524" y="420" font-family="Noto Sans, sans-serif" font-size="36" fill="#a4adc2">sudo, lock screens, polkit and 1Password.</text>'
        '</svg>'
    )


if __name__ == "__main__":
    out = pathlib.Path(sys.argv[1]) if len(sys.argv) > 1 else DEFAULT_OUT
    out.mkdir(parents=True, exist_ok=True)
    (out / "hero-dark.svg").write_text(hero_svg(DARK))
    (out / "hero-light.svg").write_text(hero_svg(LIGHT))
    dark_tile = tile_svg("#0e1014", "#7fc8ff", "#2c323f")
    (out / "icon-dark.svg").write_text(dark_tile)
    (out / "icon-light.svg").write_text(tile_svg("#f0f2f7", "#13171f", "#d5dae4"))
    (out.parent / "favicon.svg").write_text(dark_tile)
    (out / "social.svg").write_text(social_svg())

    def png(src, dst, w, h=None):
        subprocess.run(["rsvg-convert", "-w", str(w), "-h", str(h or w), "-o", str(out / dst), str(out / src)], check=True)

    png("icon-dark.svg", "icon-512.png", 512)
    png("icon-dark.svg", "apple-touch-icon.png", 180)
    png("social.svg", "social.png", 1280, 640)
    (out / "social.svg").unlink()
    print(out)
