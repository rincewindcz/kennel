# kennel

A launcher for Linux handhelds with a 640x480 screen and a gamepad, built for the R36S clone
(GA36-MB, Allwinner A23) running [goodluckOS](https://github.com/CodeZombie/goodluckOS). It replaces
goodluckOS's Puppy launcher and reads the same `.puppy` files, so existing entries and ROM folders
keep working.

<p>
<img src="docs/screenshots/home.png" alt="Home" width="49%"> <img src="docs/screenshots/details.png" alt="Details" width="49%">
<img src="docs/screenshots/stats.png" alt="Statistics" width="49%"> <img src="docs/screenshots/term.png" alt="Terminal" width="49%">
</p>

## What's inside

- **kennel**: one category at a time, a carousel with large cards, game art and book covers,
  play time and last played, favourites, hidden entries, quick settings (brightness, volume,
  output), power actions, a file browser, battery history, backup to the TF card, wallpaper and
  accent colours. Its image viewer steps through a folder's photos, upright by their EXIF
  orientation, also full screen.
- **Expert mode**: live system status, logs, processes, library diagnostics, sessions, a
  performance overlay.
- **kennel-read**: a small e-book reader for EPUB, FB2, MOBI/PDB, HTML and plain text. Scrolls by
  lines, no images, remembers the position and the reading time. A status bar with chapter, pages,
  progress, reading time and battery. Three reading fonts built in, nine more in an optional pack,
  and your own fonts in `~/.local/share/kennel/fonts`.
- **kennel-term**: a terminal for the gamepad. On-screen keyboard, suggestions from your history,
  PATH and the current folder, and a keys mode for `top`, `less`, `vi` or `alsamixer`.
- **kennel-calc**: a calculator with a basic mode (memory, percent) and a scientific mode
  (trigonometry, logarithms, powers and roots, factorial, combinations).
- **kennel-edit**: a text editor with the on-screen keyboard. Word wrap, find and replace, keeps
  line endings, saves safely and keeps unsaved text when the app is stopped.
- **kennel-music**: an album player for folders of MP3, OGG, FLAC or WAV files. Play and pause,
  previous and next, loop the track or the album, gapless.

Everything is C++20 on SDL3. kennel starts in about half a second on the A23 and draws nothing
while idle.

## Install on goodluckOS

1. Download `kennel-glos.zip` from the releases and unzip it into the HOME root of the console
   (over USB: `GA36MB -> HOME`). Optionally unzip `kennel-fonts.zip` the same way for nine more
   reading fonts.
2. In Puppy, start kennel from the System category.
3. In kennel: Settings > Launcher at boot > kennel.

If kennel ever fails to start, the launcher script falls back to Puppy. The same setting switches
back to Puppy.

Books go to `HOME/books` (or `books` on the external card).

## Controls

| Button | Home | Lists |
|---|---|---|
| D-pad, left stick | cards and categories | move |
| A | play | select |
| B | back | back |
| X | details | |
| Y | favourite | |
| L1 / R1 | 5 cards | page |
| L2 / R2 | previous / next letter | |
| L3 | search library | |
| START | quick settings | |
| SELECT | dock (settings, files, statistics, power) | |

Click the left stick or choose **Start > Search library** to search visible titles and archive
filenames. Matching ignores ASCII case, spaces and punctuation. Use the D-pad and confirm to type,
X for space and Back to delete. Press Start to browse results, L1/R1 to page, confirm to launch,
Back to edit or Y to close.

See [optional handheld integrations](docs/HANDHELD.md) for game metadata, save synchronization and GA36 USB support.

## Build

Requirements: CMake, Ninja, SDL3, SDL3_ttf, ALSA, zlib; for the console also clang and lld.

```sh
scripts/build.sh host     # run on a PC
scripts/build.sh armhf    # cross build for the console (downloads a Debian armhf sysroot)
scripts/stage-glos.sh     # build/kennel-glos.zip, build/kennel-fonts.zip
```

Running on a PC, testing and the full reference: [docs/REFERENCE.md](docs/REFERENCE.md).
Design notes: [docs/DESIGN.md](docs/DESIGN.md).

## Other systems

Device integration (launch command, power actions, backlight, mixer, library sources) lives in
`platforms/<id>.ini`. Another system needs a profile, not code changes.

## License

MIT, see [LICENSE](LICENSE). Bundled fonts (Inter, JetBrains Mono and the reading fonts in
`assets/fonts/read`, including the optional pack) are under the SIL Open Font License, Lucide icons
under ISC, stb_image, stb_vorbis, QOI and dr_mp3, dr_flac, dr_wav under MIT/public domain.

### Controller calibration and streaming

Settings includes a two-stick live test. On supported GA36 firmware the optional calibration service adds a guided setup, adjustment preview and saved system-wide ranges. Build Moonlight before staging to include a single Ports entry with first-run pairing and an Fn shortcut overlay. See [handheld setup](docs/HANDHELD.md).
