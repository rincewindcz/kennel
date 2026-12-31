#!/bin/sh
set -eu
umask 077
cd "$(dirname "$0")"
config=${XDG_CONFIG_HOME:-$HOME/.config}/kennel/moonlight
hostfile=$config/host
if [ -f /run/ga36-phone ] && [ -s "$config/phone-host" ]; then hostfile=$config/phone-host; fi
if [ ! -s "$hostfile" ]; then echo "Configure $hostfile first." >&2; exit 1;fi
host=$(cat "$hostfile")
case "$host" in ""|-*|*[!a-zA-Z0-9.:-]*) echo 'Expected a hostname or IP address' >&2;exit 1;;esac
keys=${MOONLIGHT_KEYDIR:-$PWD/keys}
mkdir -p "$keys"
export LD_LIBRARY_PATH="$PWD/lib"
export SDL_VIDEODRIVER=kmsdrm SDL_RENDER_DRIVER=opengles2 SDL_AUDIODRIVER=alsa
export SDL_KMSDRM_DEVICE_INDEX=${SDL_KMSDRM_DEVICE_INDEX:-1}
export SDL_VIDEO_KMSDRM_DEVICE_INDEX=$SDL_KMSDRM_DEVICE_INDEX
case "${1:-stream}" in
 pair|list) exec ./moonlight "$1" -keydir "$keys" "$host";;
 desktop) test -f ./desktop.so || exit 1;set -- -nomouseemulation;export LD_PRELOAD="$PWD/desktop.so";;
 stream) set --;;
 *) exit 2;;
esac
exec ./moonlight stream "$@" -keydir "$keys" -app Desktop -platform sdl -width 640 -height 360 -fps 30 -bitrate 1600 -codec h264 "$host"
