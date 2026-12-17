#!/bin/sh
set -eu
umask 077
base=/data/techo5-linux/muso-alive
stage=/run/muso-stackchan-host
[ -f /run/muso-voice-only/confirmed ]
cmp -s /run/muso-voice-only/techo5 /usr/local/bin/techo5
[ -x "$base/face" ]
[ ! -e "$base/face-alive" ] && [ ! -e "$base/stackchan-host" ]
[ -x "$stage/bridge" ] && [ -x "$stage/runtime/xs-muso" ]
pwd_before=$(pwd)
cd "$stage"
# This validates real native XS, the original MOD lifecycle and the installed Alive renderer
# before changing the face process that the user sees.
printf '1 idle 0 neutral 0 0 16\n101 idle 0 neutral 1 0 16\n201 speak .6 oh 0 0 16\n' |
 timeout 12 "$stage/bridge" -host "$stage/runtime" -alive "$base/face" > "$stage/arm-smoke.jsonl"
[ "$(wc -l < "$stage/arm-smoke.jsonl")" -eq 3 ]
[ "$(grep -c '"mouth"' "$stage/arm-smoke.jsonl")" -eq 3 ]
mkdir -m 700 "$base/stackchan-host"
for f in "$stage"/runtime/*; do cp "$f" "$base/stackchan-host/"; done
chmod 700 "$base/stackchan-host/xs-muso"
cp "$base/face" "$base/face-alive"
chmod 700 "$base/face-alive"
cp "$stage/bridge" "$base/face-next"
chmod 700 "$base/face-next"

# Record only workers executing the original renderer; never touch TECHO5 or the Redmi.
prior=""
for pid in $(pidof face || true); do
 if [ "$(readlink "/proc/$pid/exe" || true)" = "$base/face" ]; then prior="$prior $pid"; fi
done
cat > "$base/stackchan-host/rollback.sh" <<'SH'
#!/bin/sh
set -eu
d=/data/techo5-linux/muso-alive
[ -x "$d/face-alive" ]
for p in $(pidof face || true); do
 if [ "$(readlink "/proc/$p/exe" || true)" = "$d/face" ]; then kill "$p" || true; fi
done
cp "$d/face-alive" "$d/face-restore"
chmod 700 "$d/face-restore"
mv -f "$d/face-restore" "$d/face"
SH
chmod 700 "$base/stackchan-host/rollback.sh"
nohup sh -c 'sleep 100; test -e "$1" || "$2"' sh "$stage/confirmed" "$base/stackchan-host/rollback.sh" </dev/null >"$stage/rollback.log" 2>&1 &
mv -f "$base/face-next" "$base/face"
for pid in $prior; do kill "$pid" || true; done
cd "$pwd_before"
