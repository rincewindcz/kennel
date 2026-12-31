#!/bin/sh
set -eu
cd "$(dirname "$0")"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export SYNC_ROOT=$tmp/state SAVES_DIR=$tmp/saves SAVE_INDEX=$tmp/index CORE_MAP=$tmp/cores SYNC_LOCK=$tmp/lock
a=$SAVES_DIR/new/Core
b=$SYNC_ROOT/Shared
mkdir -p "$a" "$b"
printf 'new\tTest.srm\nnew\tSecond.srm\n' > "$SAVE_INDEX"
printf 111 >"$a/Test.srm"
printf abc >"$b/Second.srm"
sh bridge.sh
cmp "$a/Test.srm" "$b/Test.srm"
cmp "$a/Second.srm" "$b/Second.srm"
printf 222 >"$b/Test.srm"
sh bridge.sh
test "$(cat "$a/Test.srm")" = 222
printf 333 >"$a/Test.srm"
printf 444 >"$b/Test.srm"
rm "$b/Second.srm"
sh bridge.sh
test "$(cat "$a/Test.srm")" = 333
test "$(cat "$b/Test.srm")" = 444
test ! -f "$b/Second.srm"
test "$(cat "$a/Second.srm")" = abc
mkdir "$SAVES_DIR/new/Other"
sh bridge.sh | grep "Multiple cores"
echo PASS
