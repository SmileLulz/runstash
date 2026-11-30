#!/usr/bin/env bash

set -euo pipefail

cd "$(dirname -- "${BASH_SOURCE[0]}")"

echo "Removing Runstash build artifacts..."

rm -fv ./runstash ./runstash.exe

rm -rfv ./dist ./man ./build

rm -fv \
    ./*.pkg.tar.zst \
    ./*.pkg.tar.zst.sig \
    ./*.deb \
    ./*.rpm \
    2>/dev/null || true

for dir in packaging/*/; do
    [[ -d "$dir" ]] || continue

    rm -rfv "${dir}src"
    rm -rfv "${dir}pkg"

    rm -fv "${dir}"*.pkg.tar.zst 2>/dev/null || true
    rm -fv "${dir}"*.pkg.tar.zst.sig 2>/dev/null || true
    rm -fv "${dir}"*.src.tar.* 2>/dev/null || true
done

echo "Done."
