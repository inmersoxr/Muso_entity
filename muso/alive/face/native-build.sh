#!/bin/sh
set -e
cd "$(dirname "$0")"
PIN=a47c4919eb28502245ff1e551ab613678a97673b
if [ -z "$UPSTREAM" ]; then UPSTREAM="$PWD/upstream"; fi
if [ "$(git -C "$UPSTREAM" rev-parse HEAD)" != "$PIN" ]; then echo "Required Stackchan source: $PIN" >&2; exit 1; fi
if [ -z "$PERSONA" ]; then PERSONA=spark; fi
if [ -z "$OUT" ]; then OUT="$PWD/build/$PERSONA"; fi
if [ -z "$PYTHON" ]; then PYTHON=python3; fi
if [ -z "$CXX" ]; then CXX=g++; fi
mkdir -p "$OUT/compat/face"
"$PYTHON" generate.py "$UPSTREAM" "$OUT" "$PERSONA"
"$PYTHON" -c 'import pathlib,sys; src=pathlib.Path(sys.argv[1]).read_text(); key="  const FaceSpeechTelemetry& speechTelemetry() const {"; assert src.count(key)==1; prefix="  // Muso addition: expose upstream frame telemetry to the host.\n  const FaceAutonomicTelemetry& musoAutonomics() const { return animator_.autonomicTelemetry(); }\n"; pathlib.Path(sys.argv[2]).write_text(src.replace(key,prefix+key))' "$UPSTREAM/src/face/ProceduralFace.hpp" "$OUT/compat/face/ProceduralFace.hpp"
"$PYTHON" -c 'import pathlib,sys; src=pathlib.Path(sys.argv[1]).read_text(); key=" public:\n"; assert src.count(key)==1; extra="  // Muso: accept optional serial precision without writing debug text to IPC.\n  template <typename T> void print(const T&, int) {}\n  template <typename T> void println(const T&, int) {}\n"; pathlib.Path(sys.argv[2]).write_text(src.replace(key,key+extra))' "$UPSTREAM/test/native_stubs/Arduino.h" "$OUT/compat/Arduino.h"
set -- "$UPSTREAM/src/face/ExpressionMapper.cpp" "$UPSTREAM/src/face/FaceAnimator.cpp" "$UPSTREAM/src/face/ProceduralFace.cpp" "$UPSTREAM/src/face/SleepCue.cpp"
for unit in BreathRhythm EmbodiedEnergy EmotionModel GazeTracker HeadGaze IdleLife IntentEngine SpeechPlanner; do set -- "$@" "$UPSTREAM/src/persona/$unit.cpp"; done
"$CXX" -std=c++17 -O2 -fno-fast-math -Wall -Wextra -I "$OUT/compat" -I "$UPSTREAM/test/native_stubs" -I "$UPSTREAM/src" -I "$OUT/generated" worker.cpp "$@" -o "$OUT/muso-face" $CXXFLAGS $LDFLAGS
