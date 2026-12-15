"""Paint the watercolor charms in public/illustrations from the programs in this folder.

    HALO=~/src/halo/competition/watercolor python3 paint.py [name.wc ...] [--sheet sheet.png]

--sheet also lays the painted charms side by side in one picture, to review them at a glance.

It needs numpy, scipy and pillow, and the renderer from xikronz/halo (branch ft-inkling-watercolor).
"""
import os
import sys
from pathlib import Path

import numpy as np
from PIL import Image, ImageFilter
from scipy import ndimage

sys.path.insert(0, os.path.expanduser(os.environ["HALO"]))
import penlayer, wcpaint, wetpaper  # noqa: E402

HERE = Path(__file__).resolve().parent
OUT = HERE.parent.parent / "public" / "illustrations"
PAPER = np.array([250.0, 249.0, 244.0])
SEED = 7


def paint(source: Path) -> Image.Image:
    lines = [line for line in source.read_text().splitlines() if line.strip() and not line.startswith("#")]
    ops, notes = wcpaint.read("\n".join(line for line in lines if not line.startswith("pen ")))
    for note in notes:
        print(f"  {source.stem}: {note}")
    image = wetpaper.render(ops, seed=SEED).image
    pen = [line for line in lines if line.startswith("pen ")]
    return penlayer.draw(image, penlayer.parse("\n".join(pen))) if pen else image


def charm(image: Image.Image) -> Image.Image:
    """The painting cut out of its sheet with a margin of paper all round."""
    ink = np.clip(1 - np.asarray(image, dtype=np.float32) / PAPER, 0, 1).max(axis=-1)
    shape = ndimage.binary_fill_holes(ndimage.binary_closing(ink > 0.06, iterations=6))
    shape = ndimage.binary_opening(shape, iterations=2)
    border = ndimage.binary_fill_holes(ndimage.binary_dilation(shape, iterations=22))
    cut = image.convert("RGBA")
    cut.putalpha(Image.fromarray((border * 255).astype(np.uint8)).filter(ImageFilter.GaussianBlur(1.6)))
    cut = cut.crop(cut.getbbox())
    cut.thumbnail((480, 480), Image.Resampling.LANCZOS)
    return cut


def contact_sheet(charms: dict[str, Image.Image], path: Path, cell: int = 320, columns: int = 4):
    from PIL import ImageDraw

    rows = (len(charms) + columns - 1) // columns
    sheet = Image.new("RGB", (columns * cell, rows * (cell + 24)), (236, 236, 232))
    draw = ImageDraw.Draw(sheet)
    for index, (name, image) in enumerate(charms.items()):
        x, y = index % columns * cell, index // columns * (cell + 24)
        fitted = image.copy()
        fitted.thumbnail((cell - 24, cell - 24))
        sheet.paste(fitted, (x + (cell - fitted.width) // 2, y + (cell - fitted.height) // 2), fitted)
        draw.text((x + 8, y + cell + 4), name, fill="black")
    sheet.save(path)


if __name__ == "__main__":
    args = sys.argv[1:]
    sheet = Path(args.pop(args.index("--sheet") + 1)) if "--sheet" in args else None
    args = [arg for arg in args if arg != "--sheet"]
    sources = [Path(arg) for arg in args] or sorted(HERE.glob("*.wc"))
    painted = {}
    for source in sources:
        painted[source.stem] = charm(paint(source))
        painted[source.stem].save(OUT / f"{source.stem}.webp", quality=88, method=6)
        print("painted", source.stem)
    if sheet:
        contact_sheet(painted, sheet)
        print("sheet", sheet)
