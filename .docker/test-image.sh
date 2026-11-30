#!/bin/sh
set -eu

image=${1:?Usage: test-image.sh IMAGE}
for name in goxr goxr-server; do
    output=$(docker run --rm "$image" "$name" --version 2>&1)
    printf '%s\n' "$output" | grep -Fx " Version:    ${VERSION:-test}"
    printf '%s\n' "$output" | grep -Fx " Revision:   ${REVISION:-local}"
done
