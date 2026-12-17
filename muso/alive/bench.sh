#!/bin/sh
# Run on the Echo 5 from SSH after staging binaries and this file in a private /run directory.
set -eu
umask 077
stage=${1:?staging path required}
case "$stage" in /run/muso-bench-*) ;; *) exit 2 ;; esac
dst=/data/techo5-linux/muso-alive
daemon=/usr/local/bin/techo5
[ -x "$stage/techo5" ] && [ -x "$stage/face" ] && [ -x "$stage/conversation" ]
[ ! -e "$dst" ] || { echo "Existing Muso release untouched"; exit 1; }
if awk -v x="$daemon" '$5==x {found=1} END {exit !found}' /proc/self/mountinfo; then
  echo "Another TECHO5 bench mount is active"; exit 1
fi
mkdir -m 700 "$dst"
cp "$stage/face" "$dst/face"
cp "$stage/conversation" "$dst/muso-conversation"
chmod 700 "$dst/face" "$dst/muso-conversation"
printf '%s\n' 'Curioso, tranquilo y expresivo. Habla español natural de Latinoamérica.' > "$dst/persona.txt"
: > "$dst/show-on-boot"
# Recovery restores the original daemon only; neither firmware nor TECHO5 config is edited.
cat > "$stage/rollback" <<'SH'
#!/bin/sh
set -eu
cd "${0%/*}"
if [ -f bridge.pid ]; then
 b=$(cat bridge.pid)
 if [ "$(readlink "/proc/$b/exe" 2>/dev/null || true)" = "/data/techo5-linux/muso-alive/muso-conversation" ]; then kill "$b" || true; fi
fi
if awk '$5=="/usr/local/bin/techo5" {found=1} END {exit !found}' /proc/self/mountinfo; then
 umount /usr/local/bin/techo5
 killall techo5 || true
fi
SH
chmod 700 "$stage/rollback"
mount --bind "$stage/techo5" "$daemon"
nohup sh -c 'sleep 150; test -e "$1/bench-confirmed" || "$1/rollback"' sh "$stage" < /dev/null > "$stage/rollback.log" 2>&1 &
"$dst/muso-conversation" -key-file "$dst/openrouter.key" < /dev/null > "$stage/bridge.log" 2>&1 &
echo "$!" > "$stage/bridge.pid"
killall techo5
echo "Bench started. Automatic rollback in 150 seconds unless confirmed."
