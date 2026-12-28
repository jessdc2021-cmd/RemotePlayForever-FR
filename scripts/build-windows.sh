#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o Partage.exe ./cmd/partage
