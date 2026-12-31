#!/bin/sh
set -eu
umask 077
cd "$HOME/ports/kennel/moonlight"
config=${XDG_CONFIG_HOME:-$HOME/.config}/kennel/moonlight
export MOONLIGHT_KEYDIR=${MOONLIGHT_KEYDIR:-/opt/ga36-moonlight/keys}
if [ ! -w "$MOONLIGHT_KEYDIR" ]; then
    echo "Ask the device administrator to provision $MOONLIGHT_KEYDIR for the player."
    echo "Press Enter to return."
    read -r answer
    exit 1
fi
printf 'Sunshine host name or IP address: '
read -r host
case "$host" in ""|-*|*[!a-zA-Z0-9.:-]*) exit 1;;esac
mkdir -p "$config"
if sh ./stream.sh pair "$host"; then
    printf '%s\n' "$host" >"$config/host"
    echo 'Open Moonlight again to stream.'
else
    echo 'Pairing failed. Check Sunshine and try again.'
fi
echo 'Press Enter to return.'
read -r answer
