#!/bin/sh
set -eu

runtime=github.com/echocat/goxr/runtime
flags="-X $runtime.version=${VERSION:-test} -X $runtime.revision=${REVISION:-local} -X $runtime.built=$(date -u +%Y-%m-%dT%H:%M:%SZ)"
mkdir -p dist
for target do
    export GOOS="${target%/*}" GOARCH="${target#*/}" CGO_ENABLED=0
    suffix=''
    if [ "$GOOS" = windows ]; then suffix=.exe; fi
    for name in goxr goxr-server; do
        package=./main
        if [ "$name" = goxr-server ]; then package=./server/main; fi
        go build -ldflags "-X $runtime.name=$name $flags" -o "dist/$name-$GOOS-$GOARCH$suffix" "$package"
    done
done
