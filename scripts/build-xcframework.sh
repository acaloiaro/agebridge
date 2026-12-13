#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

out=build
framework=AgeBridgeCore

rm -rf "$out"
mkdir -p "$out"

go install golang.org/x/mobile/cmd/gomobile golang.org/x/mobile/cmd/gobind
export PATH="$(go env GOPATH)/bin:$PATH"

gomobile init
gomobile bind -target ios,iossimulator,macos -iosversion 17.0 -o "$out/$framework.xcframework" .

(cd "$out" && zip -qr "$framework.xcframework.zip" "$framework.xcframework")

swift package compute-checksum "$out/$framework.xcframework.zip"
