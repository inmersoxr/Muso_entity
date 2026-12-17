#!/bin/sh
set -eu
browser=/data/techo5-linux/muso/browser
for item in dev proc sys; do
    mkdir -p "$browser/$item"
    mountpoint -q "$browser/$item" || mount --bind "/$item" "$browser/$item"
done
mkdir -p "$browser/tmp" "$browser/run" "$browser/home/muso"
chmod 1777 "$browser/tmp"
cp /etc/resolv.conf "$browser/etc/resolv.conf"
chroot "$browser" /usr/bin/firefox-esr --version
if [ ! -e "$browser/etc/passwd" ]; then
    printf 'root:x:0:0:root:/root:/bin/sh\nmuso:x:23001:23001:Muso:/home/muso:/bin/sh\n' > "$browser/etc/passwd"
    printf 'root:x:0:\nmuso:x:23001:\n' > "$browser/etc/group"
fi
chroot "$browser" /bin/chown -R 23001:23001 /home/muso
chroot "$browser" /usr/bin/firefox-esr --help | head -12
