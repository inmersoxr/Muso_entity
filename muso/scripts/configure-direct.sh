#!/bin/sh
set -eu
hold=/run/techo5/hold
trap 'rm -f "$hold"' EXIT
touch "$hold"
for process in $(pidof techo5 || true); do
    kill -TERM "$process"
done
count=0
while pidof techo5 >/dev/null; do
    sleep 1
    count=$((count+1))
    [ "$count" -lt 12 ] || exit 1
done
/data/techo5-linux/muso/configure-direct
rm -f "$hold"
