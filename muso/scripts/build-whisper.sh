#!/bin/sh
set -eu
source_dir=$1
build_dir=$2
cmake -S "$source_dir" -B "$build_dir" \
    -DCMAKE_SYSTEM_NAME=Linux -DCMAKE_SYSTEM_PROCESSOR=armv7 \
    -DCMAKE_C_COMPILER=arm-linux-gnueabihf-gcc \
    -DCMAKE_CXX_COMPILER=arm-linux-gnueabihf-g++ \
    -DCMAKE_C_FLAGS='-mcpu=cortex-a53 -mfpu=neon-fp-armv8 -mfloat-abi=hard' \
    -DCMAKE_CXX_FLAGS='-mcpu=cortex-a53 -mfpu=neon-fp-armv8 -mfloat-abi=hard' \
    -DCMAKE_EXE_LINKER_FLAGS=-static \
    -DBUILD_SHARED_LIBS=OFF -DGGML_NATIVE=OFF -DGGML_OPENMP=OFF \
    -DWHISPER_CURL=OFF -DWHISPER_BUILD_TESTS=OFF
cmake --build "$build_dir" --target whisper-cli -j 4
