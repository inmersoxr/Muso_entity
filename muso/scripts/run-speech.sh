#!/bin/sh
umask 077
cd /data/techo5-linux/muso || exit 1
while :; do
    ./muso-speech
    sleep 5
done
