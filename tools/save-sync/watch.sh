#!/bin/sh
cd "$(dirname "$0")" || exit 1
export GOMAXPROCS=1 GOMEMLIMIT=36MiB STNOUPGRADE=1
child=
stop_peer(){
 if [ -n "$child" ];then kill "$child" 2>/dev/null; wait "$child"; child=;fi
}
trap 'stop_peer;exit 0' INT TERM
iface=${SYNC_INTERFACE:-usb0}
while :; do
 if pidof retroarch >/dev/null || pidof moonlight >/dev/null || ! ip -4 addr show "$iface" 2>/dev/null | grep -q 'inet ' || [ "$(cat "/sys/class/net/$iface/carrier" 2>/dev/null)" != 1 ];then
  stop_peer
 else
  if [ -z "$child" ] || ! kill -0 "$child" 2>/dev/null; then
   nice -n 15 ./syncthing serve --home=state --no-browser --no-upgrade --no-restart >/tmp/ga36-peer.log 2>&1 &
   child=$!
  fi
  sh bridge.sh >/tmp/ga36-save-check.log 2>&1
 fi
 sleep 15
done
