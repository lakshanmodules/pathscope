#!/bin/sh
# Builds the Windows exe. No cgo, no runtime to install.
set -e
cd "$(dirname "$0")"
VERSION="${VERSION:-V0.10}"
BUILT="${BUILT:-$(date '+%d %b %Y')}"
mkdir -p dist
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath \
  -ldflags "-s -w -H=windowsgui -X main.Version=$VERSION -X 'main.Built=$BUILT'" \
  -o dist/pathscope.exe .
echo "dist/pathscope.exe  $VERSION  $BUILT"
ls -l dist/pathscope.exe
