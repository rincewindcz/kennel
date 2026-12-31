#!/bin/sh
cd "$HOME" || exit 1
tool="$HOME"/.config/kennel/scan-v1
echo 'Game library | Missing covers and metadata'
echo 'Keep the handheld powered on during the scan.'
echo 'Online scans use Libretro via GitHub.'
if ! mkdir /tmp/ga36-library-lock 2>/dev/null; then
 echo 'Already scanning. If interrupted, reboot to retry.'
 exit 1
fi
trap 'rmdir /tmp/ga36-library-lock' EXIT
"$tool/scan" "$HOME" "$tool/data" "$@"
result=$?
sync
if [ "$result" = 0 ];then echo 'Done. Press X on a game for details.';else echo 'Scan interrupted.';fi
exit "$result"
