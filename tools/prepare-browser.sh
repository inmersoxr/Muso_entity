#!/bin/sh
set -eu
for process in $(pidof muso-bridge || true); do
    parent=$(awk '/^PPid:/ {print $2}' "/proc/$process/status")
    if tr '\000' ' ' < "/proc/$parent/cmdline" | grep -q '/run-bridge.sh'; then
        kill -TERM "$parent"
    fi
    kill -TERM "$process"
done
browser=/data/techo5-linux/muso/browser
mkdir -p "$browser"
chmod 700 "$browser"
apk --root "$browser" --initdb \
    --keys-dir /etc/apk/keys --repositories-file /etc/apk/repositories \
    add firefox-esr xorg-server xf86-video-fbdev xf86-input-libinput xinit \
    xvfb pulseaudio pulseaudio-alsa dbus font-dejavu ca-certificates \
    > /data/techo5-linux/muso/browser-install.log 2>&1
echo BROWSER_PACKAGES_INSTALLED
