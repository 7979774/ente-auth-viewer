#!/usr/bin/env bash
# ビルドした exe を dist に入れる。userdata と ente.exe には触らない。
set -euo pipefail
cd "$(dirname "$0")/.."
out=dist/EnteAuthViewer
mkdir -p "$out"
cp app/build/bin/EnteAuthViewer.exe "$out/"
ls -l "$out"
