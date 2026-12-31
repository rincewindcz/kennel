#!/bin/sh
set -eu
root=${SYNC_ROOT:-"$HOME/.ga36-sync"}
shared=$root/Shared
saves=${SAVES_DIR:-"$HOME/.config/retroarch/saves"}
index=${SAVE_INDEX:-"$HOME/.config/kennel/save-index.tsv"}
cores=${CORE_MAP:-"$HOME/.config/kennel/save-cores.tsv"}
[ -s "$index" ] && [ -d "$shared" ] && [ -d "$saves" ] || exit 1
if pidof retroarch >/dev/null || pidof moonlight >/dev/null;then exit 0;fi
mkdir -p "$root/versions" "$root/last"
lock=${SYNC_LOCK:-/tmp/kennel-save-bridge.lock}
mkdir "$lock" 2>/dev/null || exit 1
trap 'rmdir "$lock"' EXIT
lookup(){
 KEY="$1" awk -F '\t' '$2==ENVIRON["KEY"]{n++;v=$1} END{if(n==1)print v}' "$2"
}
digest(){ if [ -f "$1" ]; then sha256sum <"$1" | cut -c1-64; else echo absent; fi; }
transfer(){
 name=$1
 case "$name" in *.sync-conflict-*|.*|*/*) return;; esac
 system=$(lookup "$name" "$index")
 case "$system" in ""|.*|*/*) return;; esac
 dir=
 core=
 if [ -s "$cores" ]; then core=$(lookup "$system" "$cores");fi
 case "$core" in .*|*/*) return;; esac
 if [ -n "$core" ];then
   dir="$saves/$system/$core"
 else
   for folder in "$saves/$system"/*;do
     [ -d "$folder" ] || continue
     if [ -n "$dir" ];then echo "Multiple cores, choose one: $system";return;fi
     dir=$folder
   done
 fi
 if [ -z "$dir" ];then echo "No core folder yet: $system";return;fi
 if [ -L "$saves/$system" ] || [ -L "$dir" ] || [ -L "$dir/$name" ] || [ -L "$shared/$name" ];then return;fi
 a=$dir/$name; b=$shared/$name
 for c in "$shared/$(basename "$name" .srm)".sync-conflict-*.srm; do if [ -f "$c" ]; then echo "Conflict: $name";return;fi;done
 record=$root/last/$name
 old=absent
 if [ -f "$record" ];then old=$(cat "$record");fi
 l=$(digest "$a");r=$(digest "$b")
 if [ "$l" = "$r" ]; then
  if [ "${DRY_RUN:-0}" = 1 ];then return;fi
  if [ "$l" != "$old" ] && [ "$l" != absent ];then echo "$l" >"$record.tmp";mv "$record.tmp" "$record";fi
  return
 fi
 if [ "$old" != absent ] && { [ "$l" = absent ] || [ "$r" = absent ]; };then echo "Review deletion: $name";return;fi
 if [ "$l" = "$old" ];then from=$b;to=$a;new=$r
 elif [ "$r" = "$old" ];then from=$a;to=$b;new=$l
 else echo "Conflict: $name";return;fi
 [ -s "$from" ] || return 0
 if [ -f "$to" ] && [ "$(wc -c <"$from")" != "$(wc -c <"$to")" ];then echo "Size mismatch: $name";return;fi
 if [ "${DRY_RUN:-0}" = 1 ];then echo "Would copy $from -> $to";return;fi
 mkdir -p "$dir"
 tmp=$(mktemp "$(dirname "$to")/.ga36.XXXXXX")
 cp "$from" "$tmp"
 if [ "$old" != absent ];then
  mkdir -p "$root/versions/$old"
  cp "$to" "$root/versions/$old/$name"
  test "$(digest "$root/versions/$old/$name")" = "$old"
 fi
 if pidof retroarch >/dev/null || [ "$(digest "$tmp")" != "$new" ] || [ "$(digest "$to")" != "$old" ] || [ "$(digest "$from")" != "$new" ];then rm -f "$tmp";return;fi
 mv "$tmp" "$to"
 echo "$new" >"$record.tmp"
 mv "$record.tmp" "$record"
 echo "Copied $name"
}
for file in "$saves"/*/*/*.srm "$shared/"*.srm;do
 [ -f "$file" ] || continue
 transfer "${file##*/}"
done
