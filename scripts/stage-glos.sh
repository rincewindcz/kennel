#!/bin/bash
# Stages the armhf build for goodluckOS as a HOME tree in build/stage-glos and packs it as
# build/kennel-glos.zip (unzip into the HOME root): kennel, kennel-read, kennel-term, kennel-calc, kennel-edit,
# kennel-music, the Books, Terminal, Calculator, Text editor and Music entries, the kennel entry for starting it
# from Puppy and empty books and music folders.
# The launcher script is not included: switch launchers in Settings > Launcher at boot, or install
# tools/launcher-glos.sh.
# Reading fonts other than the core families go to build/stage-glos-fonts, packed as build/kennel-fonts.zip
# (also unzipped into the HOME root).
set -euo pipefail

repo=$(cd "$(dirname "$0")/.." && pwd)
stage=$repo/build/stage-glos
dest=$stage/ports/kennel
fonts_stage=$repo/build/stage-glos-fonts
fonts_dest=$fonts_stage/ports/kennel/assets/fonts/read
core_fonts=" Literata Inter Atkinson "
bin=$repo/build/armhf/kennel
reader=$repo/build/armhf/kennel-read
term=$repo/build/armhf/kennel-term
calc=$repo/build/armhf/kennel-calc
edit=$repo/build/armhf/kennel-edit
music=$repo/build/armhf/kennel-music

for b in "$bin" "$reader" "$term" "$calc" "$edit" "$music"; do
    [[ -x $b ]] || { echo "$b missing, run scripts/build.sh armhf" >&2; exit 1; }
done

rm -rf "$stage" "$fonts_stage" "$repo/build/kennel-glos.zip" "$repo/build/kennel-fonts.zip"
mkdir -p "$dest/assets/icons" "$dest/assets/fonts/read" "$dest/platforms" "$fonts_dest"
install -m 0755 "$bin" "$reader" "$term" "$calc" "$edit" "$music" "$repo/tools/kennel-run" "$dest/"
cp "$repo"/assets/fonts/*.* "$dest/assets/fonts/"
for f in "$repo"/assets/fonts/read/*; do
    family=$(basename "$f")
    [[ $core_fonts == *" ${family%%-*} "* ]] && cp "$f" "$dest/assets/fonts/read/" || cp "$f" "$fonts_dest/"
done
cp -r "$repo/assets/term" "$dest/assets/"
cp -r "$repo/assets/icons/20" "$repo/assets/icons/32" "$dest/assets/icons/"
cp "$repo/assets/icons/LICENSE-lucide.txt" "$dest/assets/icons/"
cp "$repo/assets/CONTRIBUTORS" "$dest/assets/"
cp "$repo/platforms/goodluckos.ini" "$dest/platforms/"
mkdir -p "$stage/.local/share/applications" "$stage/books" "$stage/music"
cp "$repo/platforms/goodluckos/"{books,terminal,calculator,editor,music,kennel}.puppy "$stage/.local/share/applications/"

# Include the client when built. Never copy pairing data or local settings.
ml=$repo/build/moonlight
if [[ -d $ml ]]; then
    install -d "$dest/moonlight/lib"
    install -m 0755 "$ml/moonlight" "$ml/desktop.so" "$repo"/tools/moonlight/{stream,launch,setup}.sh "$dest/moonlight/"
    install -m 0644 "$ml"/lib/*.so* "$dest/moonlight/lib/"
    sed 's@^COMMAND=.*@COMMAND=sh /home/player/ports/kennel/moonlight/launch.sh@' \
        "$repo/tools/moonlight/moonlight.puppy" > "$stage/.local/share/applications/moonlight.puppy"
fi

(cd "$stage" && zip -qr "$repo/build/kennel-glos.zip" ports .local books music)
(cd "$fonts_stage" && zip -qr "$repo/build/kennel-fonts.zip" ports)
echo "staged $stage, packed build/kennel-glos.zip ($(du -h "$repo/build/kennel-glos.zip" | cut -f1))"
echo "staged $fonts_stage, packed build/kennel-fonts.zip ($(du -h "$repo/build/kennel-fonts.zip" | cut -f1))"
