#!/bin/sh
# Build corresponding source of the patched XS executable; native ARMv7 requires a cross compiler.
set -eu
[ "$#" = 2 ] || { echo "usage: sh build-xs.sh /path/to/moddable-10.5.0 /path/to/output-directory" >&2; exit 2; }
this=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
source=$(CDPATH= cd -- "$1" && pwd)
mkdir -p "$2"
out=$(CDPATH= cd -- "$2" && pwd)
pin=5ecb509b60e88d3313044f8f2c725e4d14c06b88
[ "$(git -C "$source" rev-parse HEAD)" = "$pin" ]
scratch=$(mktemp -d)
trap 'test -n "$scratch" && rm -rf -- "$scratch"' EXIT INT TERM
mkdir "$scratch/source"
git -C "$source" archive "$pin" xs modules/data/text modules/data/base64 licenses | tar -x -C "$scratch/source"
sdk="$scratch/source"
export MODDABLE="$sdk"
python3 "$this/patch-xst-stdio.py" "$sdk"
for c in modules/data/text/decoder/textdecoder.c modules/data/text/encoder/textencoder.c modules/data/base64/modBase64.c; do
  cp "$sdk/$c" "$sdk/xs/makefiles/lin/"
done
cd "$sdk/xs/makefiles/lin"
make -f xst.mk -j "${JOBS:-4}" GOAL=release CC="${CC:-arm-linux-gnueabihf-gcc}" LINK_OPTIONS=-static BUILD_DIR="$scratch/build" build
cp "$scratch/build/bin/lin/release/xst" "$out/xs-muso"
cp "$sdk"/licenses/NOTICE "$sdk"/licenses/gpl-3.0.txt "$sdk"/licenses/lgpl-3.0.txt "$out/"
