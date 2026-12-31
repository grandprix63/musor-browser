#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
mkdir -p ../dist ../work
export CGO_ENABLED=0 GOARCH=amd64
GOOS=linux go build -buildvcs=false -trimpath -ldflags "-s -w" -o ../work/musor .
GOOS=windows go build -buildvcs=false -trimpath -ldflags "-H=windowsgui -s -w" -o ../work/Musor.exe .
makensis setup/windows.nsi
bash pack-linux.sh
