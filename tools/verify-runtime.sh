#!/bin/sh
set -eu
wget -qO- --header='Content-Type: application/json' --post-data='{"kind":"touch"}' http://127.0.0.1:8790/api/event
sleep 1
wget -qO- http://127.0.0.1:8790/api/state
killall -TERM muso
sleep 5
wget -qO- http://127.0.0.1:8790/api/memory
hostname
ps | grep '/muso\|./muso'
