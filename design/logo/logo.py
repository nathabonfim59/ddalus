"""logo.py [outdir]: generate the ddalus logo files (default: this folder).

The mark on one pitch grid: outer radius R = 2p, so every gap (stem to arch, arch to floor,
entrance) equals g = p - w. internal/ui/labyrinth.go draws the same geometry in the app.

Writes ddalus-mark.svg (currentColor), ddalus-icon-dark.svg / -light.svg (app tiles) and
ddalus-icon-{16..512}.png (dark tile). Needs rsvg-convert. After changing the dark tile, copy it to
packaging/icons/io.github.nathabonfim59.ddalus.svg and internal/ui/appicon.svg (a test checks they match).
site.py builds the documentation site's brand files from the same geometry.

The SVGs use filled paths only: no strokes, groups, transforms or rect rx. Fyne's SVG renderer
(window icon, in-app brand mark) does not scale stroke widths with the image, so at small sizes a
stroked mark swelled into a blob.
"""
import pathlib, subprocess, sys

def fmt(v):
    return f"{round(v, 3):g}"


def mark_shapes(w=28, xm=18, ym=18, k=1.0, t=0.0):
    """Filled path data for the mark on the 256 grid, mapped by v -> v*k + t.

    Every stroke is drawn as a filled shape: bars are rounded rectangles that overrun their end
    points by half a stroke (round caps, round joins where they overlap), arcs are half-rings.
    """
    R = 128 - xm - w / 2; p = R / 2
    cy = ym + w / 2 + R; yb = 256 - ym - w / 2
    r = R - p
    h = w / 2

    def bar(x1, y1, x2, y2):
        x0, x1_ = min(x1, x2) - h, max(x1, x2) + h
        y0, y1_ = min(y1, y2) - h, max(y1, y2) + h
        return rounded_rect(x0 * k + t, y0 * k + t, (x1_ - x0) * k, (y1_ - y0) * k, h * k)

    def arc(rad):  # semicircle over the top, centre (128, cy)
        ro, ri = (rad + h) * k, (rad - h) * k
        c, y = 128 * k + t, cy * k + t
        return (f"M{fmt(c-ro)} {fmt(y)} A{fmt(ro)} {fmt(ro)} 0 0 1 {fmt(c+ro)} {fmt(y)} "
                f"L{fmt(c+ri)} {fmt(y)} A{fmt(ri)} {fmt(ri)} 0 0 0 {fmt(c-ri)} {fmt(y)} Z")

    return [
        # outer wall, entrance between the feet
        bar(128-p, yb, 128-R, yb), bar(128-R, yb, 128-R, cy), arc(R), bar(128+R, cy, 128+R, yb), bar(128+R, yb, 128+p, yb),
        # inner ridge
        bar(128-r, yb-p, 128-r, cy), arc(r), bar(128+r, cy, 128+r, yb-p),
        # the stem, walking in
        bar(128, yb, 128, cy),
    ]


def filled(shapes, color):
    return "".join(f'<path d="{d}" fill="{color}"/>' for d in shapes)


def rounded_rect(x, y, wd, ht, r):
    r = min(r, wd / 2, ht / 2)
    x1, y1 = x + wd, y + ht
    return (f"M{fmt(x+r)} {fmt(y)} H{fmt(x1-r)} A{fmt(r)} {fmt(r)} 0 0 1 {fmt(x1)} {fmt(y+r)} "
            f"V{fmt(y1-r)} A{fmt(r)} {fmt(r)} 0 0 1 {fmt(x1-r)} {fmt(y1)} "
            f"H{fmt(x+r)} A{fmt(r)} {fmt(r)} 0 0 1 {fmt(x)} {fmt(y1-r)} "
            f"V{fmt(y+r)} A{fmt(r)} {fmt(r)} 0 0 1 {fmt(x+r)} {fmt(y)} Z")


def mark_svg(color="currentColor"):
    return f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 256 256">{filled(mark_shapes(), color)}</svg>'


def tile_svg(bg, fg, edge):
    """The mark at 0.6 scale, centred, on the rounded app tile (240 of 256, radius 56, 1px edge).
    The edge is a filled square under a 1-unit-smaller tile, not a stroke."""
    return (f'<svg xmlns="http://www.w3.org/2000/svg" width="256" height="256" viewBox="0 0 256 256">'
            f'<path d="{rounded_rect(8, 8, 240, 240, 56)}" fill="{edge}"/>'
            f'<path d="{rounded_rect(9, 9, 238, 238, 55)}" fill="{bg}"/>'
            f'{filled(mark_shapes(k=0.6, t=128 * 0.4), fg)}</svg>')


if __name__ == "__main__":
    out = pathlib.Path(sys.argv[1] if len(sys.argv) > 1 else pathlib.Path(__file__).resolve().parent)
    out.mkdir(parents=True, exist_ok=True)
    (out / "ddalus-mark.svg").write_text(mark_svg())
    (out / "ddalus-icon-dark.svg").write_text(tile_svg("#0e1014", "#7fc8ff", "#2c323f"))
    (out / "ddalus-icon-light.svg").write_text(tile_svg("#f0f2f7", "#13171f", "#d5dae4"))
    for s in (16, 32, 48, 64, 128, 256, 512):
        subprocess.run(["rsvg-convert", "-w", str(s), "-h", str(s), "-o", str(out / f"ddalus-icon-{s}.png"),
                        str(out / "ddalus-icon-dark.svg")], check=True)
    print(out)
