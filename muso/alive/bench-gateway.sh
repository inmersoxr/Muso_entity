#!/bin/sh
set -eu
umask 077
release=${1:?release path required}
case "$release" in /run/muso-v3) ;; *) exit 2 ;; esac
old=/run/muso-bench-1
original=/usr/local/bin/techo5
[ -x "$release/techo5" ] && [ -f "$old/bench-confirmed" ]
cmp -s "$original" "$old/techo5" || { echo "Unexpected baseline"; exit 1; }
for port in 10301 10302 18792; do
 nc -z -w 2 127.0.0.1 "$port" >/dev/null 2>&1 || { echo "Missing dependency: $port"; exit 1; }
done
cat > "$release/rollback" <<'SH'
#!/bin/sh
set -eu
cd "${0%/*}"
rm -f /run/muso-echo-local-voice
if cmp -s "$PWD/techo5" /usr/local/bin/techo5; then
 umount /usr/local/bin/techo5
 killall techo5 || true
fi
SH
chmod 700 "$release/rollback"
mount --bind "$release/techo5" "$original"
: > /run/muso-echo-local-voice
nohup sh -c 'sleep 140; test -e "$1/confirmed" || "$1/rollback"' sh "$release" </dev/null >"$release/rollback.log" 2>&1 &
killall techo5
# Only the prior experimental OpenRouter process owned by this task, not the user's satellite.
if [ -f "$old/bridge.pid" ]; then
 p=$(cat "$old/bridge.pid")
 if [ "$(readlink "/proc/$p/exe" 2>/dev/null || true)" = /data/techo5-linux/muso-alive/muso-conversation ]; then kill "$p" || true; fi
fi
