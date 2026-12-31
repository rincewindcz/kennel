#!/bin/sh
set -eu
umask 077
cd "$(dirname "$0")"
config=${XDG_CONFIG_HOME:-$HOME/.config}/kennel/moonlight
hostfile=$config/host
if [ -f /run/ga36-phone ] && [ -s "$config/phone-host" ]; then hostfile=$config/phone-host; fi
if [ "${1:-}" = pair ] && [ -n "${2:-}" ]; then
 host=$2
else
if [ ! -s "$hostfile" ]; then echo "Configure $hostfile first." >&2; exit 1;fi
host=$(cat "$hostfile")
fi
case "$host" in ""|-*|*[!a-zA-Z0-9.:-]*) echo 'Expected a hostname or IP address' >&2;exit 1;;esac
keys=${MOONLIGHT_KEYDIR:-$PWD/keys}
mkdir -p "$keys"
export LD_LIBRARY_PATH="$PWD/lib"
export SDL_VIDEODRIVER=kmsdrm SDL_RENDER_DRIVER=opengles2 SDL_AUDIODRIVER=alsa
export SDL_KMSDRM_DEVICE_INDEX=${SDL_KMSDRM_DEVICE_INDEX:-1}
export SDL_VIDEO_KMSDRM_DEVICE_INDEX=$SDL_KMSDRM_DEVICE_INDEX
# Only this GA36 gamepad GUID matches. Respect an existing SDL override.
if [ -z "${SDL_GAMECONTROLLERCONFIG:-}" ]; then
 export SDL_GAMECONTROLLERCONFIG='1900c621474133362d4d422047616d00,GA36-MB Gamepad,dpleft:b15,rightx:a2,dpright:b16,rightshoulder:b5,dpdown:b14,righty:a3,leftshoulder:b4,y:b3,x:b2,b:b0,a:b1,dpup:b13,back:b8,leftstick:b11,start:b9,lefty:a1,guide:b10,lefttrigger:b6,righttrigger:b7,rightstick:b12,leftx:a0,platform:Linux,'
fi
case "${1:-stream}" in
 pair|list) exec ./moonlight "$1" -keydir "$keys" "$host";;
 stream|desktop)
  set --
  if [ -r ./desktop.so ]; then
   set -- -nomouseemulation
   export LD_PRELOAD="$PWD/desktop.so"
  fi;;
 *) exit 2;;
esac
exec ./moonlight stream "$@" -keydir "$keys" -app Desktop -platform sdl -width 640 -height 360 -fps 30 -bitrate 1600 -codec h264 "$host"
