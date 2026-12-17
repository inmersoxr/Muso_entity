#!/bin/sh
set -eu
[ "$#" -eq 2 ] || { echo "usage: sh build.sh /path/to/techo5-v1.6.79 /path/to/output"; exit 2; }
here=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
src=$(CDPATH= cd -- "$1" && pwd)
mkdir -p "$2"
out=$(CDPATH= cd -- "$2" && pwd)
tmp=$(mktemp -d)
trap 'test -n "$tmp" && rm -rf -- "$tmp"' EXIT INT TERM
cp -a "$src/." "$tmp/"
cp "$here/screen.go.template" "$tmp/echod/internal/feature/display/muso_screen.go"
cp "$here/think.go.template" "$tmp/echod/internal/feature/assistant/muso_think.go"
cp "$here/think_test.go.template" "$tmp/echod/internal/feature/assistant/muso_think_test.go"
cp "$here/brain.go.template" "$tmp/echod/internal/config/muso_brain.go"
cp "$here/surface.go.template" "$tmp/echod/internal/feature/voice/muso_surface.go"
for file in "$here"/commands/muso_local_*.go; do cp "$file" "$tmp/echod/internal/feature/assistant/"; done
python3 - "$tmp" <<'PY'
from pathlib import Path
import sys
base = Path(sys.argv[1]) / "echod/internal/feature"
def edit(file, old, new):
    path = base / file
    s = path.read_text()
    if s.count(old) != 1:
        raise SystemExit("Unexpected TECHO5 source: " + file)
    path.write_text(s.replace(old, new))
edit("display/custom_screens.go",
     'id := config.Get().Screen.IdleScreen',
     'id := config.Get().Screen.IdleScreen\n\tif musoBootFace { id = musoID }')
edit("display/custom_screens.go",
     'if !ok || s.phase != "idle" || over {',
     'if !ok || (s.phase != "idle" && name != musoID) || over {')
edit("../config/store.go", 'func Get() Config { return store().Get() }', 'func Get() Config { return musoBrain(store().Get()) }')
edit("assistant/assistant.go",
     'b := config.Get().Brain\n\tc := &llm.Client{',
     'b := config.Get().Brain\n\tif endpoint := strings.TrimRight(b.LLM, "/"); endpoint == musoDirectEndpoint || endpoint == musoGatewayEndpoint { return musoThink(ctx, heard, endpoint) }\n\tc := &llm.Client{')
PY
cd "$tmp/echod"
gofmt -w internal/feature/display/muso_screen.go internal/feature/display/custom_screens.go internal/feature/assistant/muso_think*.go internal/feature/assistant/assistant.go
go test ./internal/feature/assistant -run '^TestMuso' -count=1
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -trimpath -o "$out/techo5-muso-arm" ./cmd/echod
