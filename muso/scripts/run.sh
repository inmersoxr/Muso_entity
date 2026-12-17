#!/bin/sh
umask 077
cd /data/techo5-linux/muso || exit 1
hostname muso
while :; do
    ./muso -memory /data/techo5-linux/muso/memory.json -listen 127.0.0.1:8790
    sleep 3
done
