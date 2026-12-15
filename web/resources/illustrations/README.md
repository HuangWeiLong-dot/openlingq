# Illustrations

The little watercolors on the site (the hero, sign-in, onboarding, the dashboard and the empty pages) are painted, not drawn. Each `.wc` file here is a short program for the deterministic watercolor renderer of [xikronz/halo](https://github.com/xikronz/halo/tree/ft-inkling-watercolor/competition/watercolor), which paints it on simulated damp paper. `paint.py` paints every program, cuts the painting out of its sheet with a margin of paper, like a paper charm, and writes it to `public/illustrations/<name>.webp`. The React side is `components/illustration.tsx`. The skill `.agents/skills/watercolor-illustrations` has the craft notes: what works, sizes and where each one is used.

## Repainting

```bash
git clone -b ft-inkling-watercolor https://github.com/xikronz/halo ~/src/halo
pip install numpy scipy pillow
HALO=~/src/halo/competition/watercolor python3 paint.py          # all of them
HALO=~/src/halo/competition/watercolor python3 paint.py pear.wc  # one
```

The same program always gives the same picture. Add a new name to `IllustrationName` when you add a program.

## The language

One step a line, on a 512 by 512 sheet; load and water are percentages. Lines starting with `#` are notes.

```
wet cx cy rx ry amount                    dampen the paper so the next paint bleeds
ellipse pigment load water cx cy rx ry
wash pigment load water x y x y ...       a filled shape with rounded corners
stroke pigment width load water x y ...   a brush stroke, swelling in the middle
dry ticks                                 let it dry before the next layer
pen pigment x y x y ...                   a dry crayon line on top, after the paint (at most 6)
```

Pigments: rose, vermilion, coral, ochre, lemon, moss, olive, teal, sky, indigo, violet, umber, ink, and `white` for the pen. Pigment only darkens the paper, so paint light washes first, `dry`, then the darker details. At most 48 paint steps.
