#!/bin/sh
set -eu
cd "$HOME/ports/kennel/moonlight"
config=${XDG_CONFIG_HOME:-$HOME/.config}/kennel/moonlight
export MOONLIGHT_KEYDIR=${MOONLIGHT_KEYDIR:-/opt/ga36-moonlight/keys}
if [ ! -s "$config/host" ]; then
    exec ../kennel-term -e 'sh "$HOME/ports/kennel/moonlight/setup.sh"'
fi
exec sh ./stream.sh
