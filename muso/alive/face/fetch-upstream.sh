#!/bin/sh
set -eu
cd "$(dirname "$0")"
pin=a47c4919eb28502245ff1e551ab613678a97673b
if [ -e upstream ]; then
    test "$(git -C upstream rev-parse HEAD)" = "$pin"
    exit
fi
git init -q upstream
git -C upstream fetch -q --depth=1 --filter=blob:none https://github.com/RobVanProd/stackchan_alive.git "$pin"
git -C upstream sparse-checkout init --cone
git -C upstream sparse-checkout set src/face src/persona src/config test/native_stubs personas/spark tools data bridge docs/media/voice
git -C upstream checkout -q FETCH_HEAD
