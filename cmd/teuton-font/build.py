# /// script
# requires-python = ">=3.11"
# dependencies = ["fonttools[woff]==4.69.1"]
# ///
"""Add the missing accented Latin letters to Teuton Fett.

Teuton Fett has the Latin-1 and Latin Extended-A letters, but not the
Vietnamese letters. This script makes each missing letter from the base
letter and the marks of the font, as outlines (CFF has no composite glyphs).
docs/fonts.md has the steps.

Run it with `mage fonts:teuton`, which gives it the original font. uv reads
the dependencies from the header of this file.

Usage: uv run --script build.py IN.ttf OUT.ttf [OUT.woff]
"""

import sys
import unicodedata

from fontTools.pens.boundsPen import BoundsPen
from fontTools.pens.recordingPen import RecordingPen
from fontTools.pens.t2CharStringPen import T2CharStringPen
from fontTools.pens.transformPen import TransformPen
from fontTools.ttLib import TTFont

ABOVE = {
    0x0300: "grave",
    0x0301: "acute",
    0x0302: "circumflex",
    0x0303: "tilde",
    0x0304: "macron",
    0x0306: "breve",
    0x0307: "dotaccent",
    0x0308: "dieresis",
    0x0309: "hookabove",
    0x030A: "ring",
    0x030B: "hungarumlaut",
    0x030C: "caron",
}
BELOW = {0x0323: "dotbelow"}
HORN = 0x031B
SIDE_MARKS = {"acute", "grave", "hookabove"}
RANGES = [(0x00C0, 0x024F), (0x1E00, 0x1EFF)]

# The capital marks of Teuton Fett are flatter than the small marks. Use
# them over capitals and over the small letters with an ascender.
TALL = set("bdfhklt")

# A mark above sits this far above the first mark, when two marks stack.
STACK_GAP = 30

# An acute, a grave or a hook after a circumflex goes at its top right, and
# overlaps the circumflex box by this much.
SIDE_OVERLAP = 40

# The hook above is the hook of the question mark, this tall in marks, and
# this much wider than its scale.
HOOK_HEIGHT = 1.35
HOOK_WIDEN = 1.35


def bounds(gs, parts):
    pen = BoundsPen(gs)
    for name, t in parts:
        gs[name].draw(TransformPen(pen, t))
    return pen.bounds


def move(dx, dy):
    return (1, 0, 0, 1, dx, dy)


class Builder:
    """Make new glyphs from the glyphs of one CFF font."""

    def __init__(self, font):
        self.font = font
        self.gs = font.getGlyphSet()
        self.cmap = font.getBestCmap()
        self.hmtx = font["hmtx"]
        self.new = {}
        self.helpers()

    def box(self, name, t=move(0, 0)):
        return bounds(self.gs, [(name, t)])

    def width(self, name):
        if name in self.new:
            return self.new[name][0]
        return self.hmtx[name][0]

    def parts(self, name):
        if name in self.new:
            return self.new[name][1]
        return [(name, move(0, 0))]

    def add(self, name, width, parts, code=None):
        self.new[name] = (width, parts, code)
        self.gs = _Overlay(self.font.getGlyphSet(), self)

    def helpers(self):
        """Make the hook above, from the hook of the question mark."""
        q = _contours(self.gs, "question")
        hook = max(q, key=lambda c: c[1][3] - c[1][1])[0]
        self.add("_qhook", self.hmtx["question"][0], [])
        self.new["_qhook"] = (self.hmtx["question"][0], hook, None)
        for name, mark in (("hookabove", "acute"), ("hookabove.case", "Acute")):
            hb, mb = self.box("_qhook"), self.box(mark)
            # Scale the width more than the height, so that the hook keeps
            # the weight of the other marks.
            sy = HOOK_HEIGHT * (mb[3] - mb[1]) / (hb[3] - hb[1])
            sx = sy * HOOK_WIDEN
            dx = (mb[0] + mb[2]) / 2 - sx * (hb[0] + hb[2]) / 2
            t = (sx, 0, 0, sy, dx, mb[1] - sy * hb[1])
            self.add(name, self.width(mark), [("_qhook", t)])

    def mark(self, name, tall):
        case = name[0].upper() + name[1:]
        if name == "hookabove":
            return "hookabove.case" if tall else name
        if tall and case in self.gs:
            return case
        return name

    def mark_center(self, base):
        """Return the x of the middle of a mark above base, from a composite."""
        top = self.box(base)[3]
        for m in ("acute", "circumflex", "dieresis", "grave", "tilde"):
            n = (base if base != "dotlessi" else "i") + m
            if n not in self.cmap.values() or n == base:
                continue
            marks = [b for _, b in _contours(self.gs, n) if b[1] > top + 5]
            if marks:
                return (min(b[0] for b in marks) + max(b[2] for b in marks)) / 2
        b = self.box(base)
        return (b[0] + b[2]) / 2

    def compose(self, code):
        nfd = unicodedata.normalize("NFD", chr(code))
        base, marks = nfd[0], [ord(c) for c in nfd[1:]]
        if ord(base) not in self.cmap or not marks:
            return None
        if any(m not in ABOVE and m not in BELOW and m != HORN for m in marks):
            return None
        above = [m for m in marks if m in ABOVE]
        below = [m for m in marks if m in BELOW]
        horn = HORN in marks
        tall = base.isupper() or base in TALL

        start, rest = self.cmap[ord(base)], above
        if above:
            pre = unicodedata.normalize("NFC", base + chr(above[0]))
            if len(pre) == 1 and ord(pre) in self.cmap:
                start, rest = self.cmap[ord(pre)], above[1:]
            elif base in "ij":
                start = "dotlessi" if base == "i" else start

        letter = self.cmap[ord(base)]
        parts = list(self.parts(start))
        width = self.width(start)
        center = self.mark_center("dotlessi" if base == "i" else letter)
        prev = ABOVE[above[0]] if start != letter and start != "dotlessi" else None
        prev_box = self.mark_box(start, "dotlessi" if base == "i" else letter) if prev else None

        for m in rest:
            name = ABOVE[m]
            mk = self.mark(name, tall)
            mb = self.box(mk)
            if prev is None:
                dx, dy = center - (mb[0] + mb[2]) / 2, 0
            elif prev == "circumflex" and name in SIDE_MARKS:
                dx = prev_box[2] - mb[0] - SIDE_OVERLAP
                dy = prev_box[3] - mb[1] - SIDE_OVERLAP
            else:
                dx = center - (mb[0] + mb[2]) / 2
                dy = prev_box[3] + STACK_GAP - mb[1]
            parts.append((mk, move(dx, dy)))
            prev, prev_box = name, self.box(mk, move(dx, dy))

        if horn:
            parts.append(self.horn(letter, tall))

        for m in below:
            db = self.box("dotaccent")
            lb = self.box(letter)
            dx = (lb[0] + lb[2]) / 2 - (db[0] + db[2]) / 2
            dy = -50 - db[3] + min(lb[1], 0)
            parts.append(("dotaccent", move(dx, dy)))

        return width, parts

    def mark_box(self, glyph, letter):
        top = self.box(letter)[3]
        marks = [b for _, b in _contours(self.gs, glyph) if b[1] > top + 5]
        return (
            min(b[0] for b in marks),
            min(b[1] for b in marks),
            max(b[2] for b in marks),
            max(b[3] for b in marks),
        )

    def horn(self, letter, tall):
        """Return the horn: the comma, turned, on the top right of O or U."""
        lb, cb = self.box(letter), self.box("comma")
        s = 0.8 if tall else 0.7
        x = lb[2] - 0.22 * (lb[2] - lb[0])
        y = lb[3] - 0.08 * (lb[3] - lb[1])
        # Turn the comma by 180 degrees: its dot goes into the letter, and
        # its tail goes up and to the right.
        return ("comma", (-s, 0, 0, -s, x + s * cb[2], y - s * 100 + s * cb[3]))

    def bar_d(self, code, base):
        """Make Đ or Ð: D with the bar of the hyphen across the stem."""
        hb, db = self.box("hyphen"), self.box(base)
        mid = (db[1] + db[3]) / 2
        sx = (0.45 * (db[2] - db[0]) + 20) / (hb[2] - hb[0])
        t = (sx, 0, 0, 1, db[0] - 20 - sx * hb[0], mid - (hb[1] + hb[3]) / 2)
        self.add(_name(code), self.width(base), self.parts(base) + [("hyphen", t)], code)

    def build(self):
        for code in (0x00D0, 0x0110):
            if code not in self.cmap:
                self.bar_d(code, "D")
        for lo, hi in RANGES:
            for code in range(lo, hi + 1):
                if code in self.cmap:
                    continue
                made = self.compose(code)
                if made:
                    self.add(_name(code), made[0], made[1], code)

    def write(self):
        """Put the new glyphs in the font: CFF, hmtx, cmap and the kerning."""
        font = self.font
        cff = font["CFF "].cff
        top = cff.topDictIndex[0]
        cs = top.CharStrings
        src = font.getGlyphSet()
        names = [n for n, v in self.new.items() if v[2] is not None]
        for name in names:
            width, parts, code = self.new[name]
            pen = T2CharStringPen(width, src)
            _Glyph(src, self, name).draw(pen)
            c = pen.getCharString(private=top.Private, globalSubrs=cff.GlobalSubrs)
            cs.charStringsIndex.append(c)
            cs.charStrings[name] = len(cs.charStringsIndex) - 1
            top.charset.append(name)
            bp = BoundsPen(src)
            _Glyph(src, self, name).draw(bp)
            lsb = bp.bounds
            self.hmtx.metrics[name] = (width, int(round(lsb[0])) if lsb else 0)
            for table in font["cmap"].tables:
                if table.isUnicode():
                    table.cmap[code] = name
        font.setGlyphOrder(list(top.charset))
        self.kern(names)
        return names

    def _flat(self, parts, t0=move(0, 0)):
        for p, t in parts:
            t = _mul(t0, t)
            if isinstance(p, str) and p in self.new:
                inner = self.new[p][1]
                if isinstance(inner, RecordingPen):
                    yield inner, t
                else:
                    yield from self._flat(inner, t)
            else:
                yield p, t

    def kern(self, names):
        """Give each new glyph the kerning classes of its base letter."""
        base = {}
        for name in names:
            ch = chr(self.new[name][2])
            b = unicodedata.normalize("NFD", ch)[0]
            if ch in "ĐÐ":
                b = "D"
            base[name] = self.cmap[ord(b)]
        for lookup in self.font["GPOS"].table.LookupList.Lookup:
            for st in lookup.SubTable:
                if getattr(st, "ExtSubTable", None):
                    st = st.ExtSubTable
                if lookup.LookupType not in (2, 9) or getattr(st, "Format", 0) != 2:
                    continue
                cov = st.Coverage.glyphs
                for name, b in base.items():
                    if b in cov and name not in cov:
                        cov.append(name)
                        if b in st.ClassDef1.classDefs:
                            st.ClassDef1.classDefs[name] = st.ClassDef1.classDefs[b]
                    if b in st.ClassDef2.classDefs:
                        st.ClassDef2.classDefs[name] = st.ClassDef2.classDefs[b]


class _Overlay(dict):
    """Serve the font's glyphs and the new glyphs to the pens."""

    def __init__(self, gs, builder):
        super().__init__()
        self.gs, self.b = gs, builder

    def __contains__(self, name):
        return name in self.b.new or name in self.gs

    def __getitem__(self, name):
        if name in self.b.new:
            return _Glyph(self.gs, self.b, name)
        return self.gs[name]


class _Glyph:
    def __init__(self, gs, b, name):
        self.gs, self.b, self.name = gs, b, name

    def draw(self, pen):
        for p, t in self.b._flat([(self.name, move(0, 0))]):
            if isinstance(p, str):
                self.gs[p].draw(TransformPen(pen, t))
            else:
                p.replay(TransformPen(pen, t))


def _contours(gs, name):
    rec = RecordingPen()
    gs[name].draw(rec)
    out, cur = [], RecordingPen()
    for op, args in rec.value:
        cur.value.append((op, args))
        if op in ("closePath", "endPath"):
            b = BoundsPen(None)
            cur.replay(b)
            out.append((cur, b.bounds))
            cur = RecordingPen()
    return out


def _mul(a, b):
    a1, b1, c1, d1, e1, f1 = a
    a2, b2, c2, d2, e2, f2 = b
    return (
        a1 * a2 + c1 * b2,
        b1 * a2 + d1 * b2,
        a1 * c2 + c1 * d2,
        b1 * c2 + d1 * d2,
        a1 * e2 + c1 * f2 + e1,
        b1 * e2 + d1 * f2 + f1,
    )


def _name(code):
    return f"uni{code:04X}"


def main():
    src, out = sys.argv[1], sys.argv[2]
    font = TTFont(src)
    b = Builder(font)
    b.build()
    names = b.write()
    font.save(out)
    print(f"added {len(names)} letters:")
    print("".join(chr(b.new[n][2]) for n in names))
    if len(sys.argv) > 3:
        font = TTFont(out)
        font.flavor = "woff"
        font.save(sys.argv[3])


if __name__ == "__main__":
    main()
