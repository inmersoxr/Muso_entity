#!/bin/sh
set -eu
voice=/data/techo5-linux/muso/voice
mkdir -p "$voice/root"
for package in "$voice"/packages/*.apk; do
    tar -xzf "$package" -C "$voice/root" 2>/dev/null
done
export LD_LIBRARY_PATH="$voice/root/usr/lib:$voice/root/lib"
export ESPEAK_DATA_PATH="$voice/root/usr/share/espeak-ng-data"
/usr/bin/time -v "$voice/root/usr/bin/espeak-ng" -v es -w "$voice/test.wav" 'Hola, soy Muso. Esta es una prueba de voz local.'
ls -l "$voice/test.wav"
