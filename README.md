# Gravedigger

Go translation toolkit for **Dangerous Dave in the Haunted Mansion** (DOS, 1991).

Extracts translatable resources from the game into editable formats and repacks them into working game files, enabling fan translations.

Supports longer replacement strings by relocating text and patching cross-references, subject to the game's buffer limits.

## Usage

```text
gravedigger unpack <game_dir> <output_dir>
gravedigger repack <output_dir> <repacked_dir>
```

`unpack` reads original game files (`.DD2`, `.EXE`) and produces editable assets:

| Resource | Format | Notes |
|---|---|---|
| Text strings (menus, messages, win/lose screens) | XLSX | On `Тексты`: ID, English original, Russian translation; blank translations retain the original |
| Pictures and sprites | PNG | Keep the original dimensions and EGA palette |
| Embedded EXE artwork | PNG | `exe/the_end.png`, 40 death-animation frames, and 32 interface tiles |
| Game font | PNG + XLSX | Edit letters and outlines in `game_font.png`; assign characters on the `Шрифт` sheet in `strings.xlsx` |
| Anti-piracy exit screen (80×25 VGA text mode) | [XBIN](https://web.archive.org/web/20120204063040/http://www.acid.org/info/xbin/x_spec.htm) | Edit text and the VGA font in [Moebius](https://github.com/blocktronics/moebius), a free ANSI/XBIN art editor |

`repack` takes the edited assets and rebuilds game files ready to play. Keep the extracted `translatable/` and `meta/` directories together.

`intro.png` contains only the 256×64 animated Gamer's Edge logo. Keep that canvas
and its blue transparent-key colour. The game draws the 320×200 star field and
the bottom copyright/hint separately, so a full-screen capture cannot replace
this logo. Picture and sprite PNG export uses the standard 16-colour EGA RGBI
palette matching the game. Indexed PNGs and RGB PNGs can be imported; colours
are matched to game indices independently of their positions in the PNG palette. Arbitrary colours
and alpha transparency are rejected for game pictures and sprites.

`strings.xlsx` is one shared workbook. Its first sheet, `Тексты`, has three
columns headed `ID`, `Английский`, and `Русский`. Keep IDs and English originals
unchanged; rows can be reordered because each translation is bound by its ID.
Repeated phrases with different IDs can have different translations. Blank
translations retain the original; translations can exceed the original length.
The second sheet, `Шрифт`, contains the character assignments for the PNG font.
For SP's two-column exchange, use the English and Russian columns without their
header. Copy returned translations into `Русский` on the matching rows, keeping
IDs, originals, and `Шрифт` in the working workbook. Preserve the exported row
order throughout this two-column exchange and do not merge repeated originals;
without IDs, their different translations can only be matched by position.

The `translatable/exe/` directory contains 73 images embedded in the executable:
`the_end.png` (208×56), eight death animations with five 48×48 frames each,
and `ui_01.png` through `ui_32.png` (8×8 window and interface tiles).
Keep their dimensions and opaque EGA colours. All 73 files are required when
repacking.

The font atlas is a 320×120 PNG with 16 columns and 6 rows of bordered 20×20 cells.
Cells are numbered 1–96, with small numbers below the artwork. Draw in the 16×10 area
one pixel inside the top-left border: white is the letter, black is its outline,
and transparency is the background. Keep the frames and numbers unchanged; the numbers
match the `number` column on the `Шрифт` sheet. Change `symbol` only when assigning
a different character to a cell. Cell 96 is reserved and marked `служебный` in the sheet.

Edited letters get their width from the rightmost drawn pixel, including the outline;
left margins stay in place. The game allows widths up to 10 pixels and has a fixed
total font capacity. Unchanged and empty cells retain their original spacing.
Cyan preserves rare custom font pixels without an outline-mask bit. Keep exact
colours and transparency without smoothing. PNG and the font sheet are required.

Output directories must be empty and must not overlap their input directories.
For Cyrillic DOS startup and error messages, select code page 866 in DOS.

## Installation

Download a standalone binary from [GitHub Releases](../../releases).

Or run from source (Go 1.25+):

```sh
go run ./cmd/gravedigger --help
```

## Acknowledgements

- [dangerous-dave-re](https://github.com/gmegidish/dangerous-dave-re) by Gil Megidish — reverse-engineered game format documentation and reference implementation
- [gamecompjs](https://github.com/camoto-project/gamecompjs) by Adam Nielsen — PKLITE decompression algorithm reference
- [OpenTESArena ExeUnpacker](https://github.com/afritz1/OpenTESArena) by afritz1 — PKLITE decompression reference
- [depklite](https://github.com/hackerb9/depklite) by hackerb9 / NY00123 — PKLITE decompression reference
- [UNLZEXE](https://github.com/mywave82/unlzexe) by Mitugu Kurizono / Stian Skjelstad — LZEXE decompression algorithm reference
- [unpacklzexe](https://github.com/samrussell/unpacklzexe) by Sam Russell — LZEXE decompression reference (Python)

## License

[GPL-3.0-or-later](LICENSE)
