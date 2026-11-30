#!/usr/bin/env bash

set -euo pipefail

ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd -P)"
cd "$ROOT"

VERSION="${VERSION:-$(tr -d '[:space:]' < VERSION)}"
COMMIT="${COMMIT:-$(git rev-parse --short HEAD 2>/dev/null || echo unknown)}"
BUILD_DATE="${BUILD_DATE:-$(date -u +%Y-%m-%dT%H:%M:%SZ)}"

OUTDIR="${1:-dist}"

if [[ -z "$VERSION" ]]; then
    echo "Error: VERSION must not be empty." >&2
    exit 1
fi

mkdir -p "$OUTDIR"

MODULE="github.com/SmileLulz/runstash"

LDFLAGS="-s -w"
LDFLAGS+=" -X ${MODULE}/src/cmd.Version=${VERSION}"
LDFLAGS+=" -X ${MODULE}/src/cmd.Commit=${COMMIT}"
LDFLAGS+=" -X ${MODULE}/src/cmd.BuildDate=${BUILD_DATE}"

TARGETS=(
    "linux/amd64"
    "linux/arm64"
    "linux/arm"
    "linux/riscv64"
    "darwin/amd64"
    "darwin/arm64"
    "windows/amd64"
    "windows/arm64"
    "android/arm64"
)

for target in "${TARGETS[@]}"; do
    os="${target%/*}"
    arch="${target#*/}"

    ext=""
    [[ "$os" == "windows" ]] && ext=".exe"

    bin="$OUTDIR/runstash-$VERSION-$os-$arch$ext"

    echo
    echo "Building $os/$arch -> $bin"

    env_args=(
        "CGO_ENABLED=0"
        "GOOS=$os"
        "GOARCH=$arch"
    )

    [[ "$arch" == "arm" ]] && env_args+=("GOARM=7")

    env "${env_args[@]}" go build \
        -trimpath \
        -buildvcs=false \
        -ldflags "$LDFLAGS" \
        -o "$bin" \
        ./src
done

# Generate SHA-256 checksums.
files=()

for file in "$OUTDIR"/*; do
    [[ -f "$file" ]] || continue
    [[ "$(basename "$file")" == "checksums.txt" ]] && continue

    files+=("$(basename "$file")")
done

if ((${#files[@]} > 0)); then
    (
        cd "$OUTDIR"

        if command -v sha256sum >/dev/null 2>&1; then
            sha256sum -- "${files[@]}" > checksums.txt
        elif command -v shasum >/dev/null 2>&1; then
            shasum -a 256 "${files[@]}" > checksums.txt
        else
            echo "Error: sha256sum or shasum is required." >&2
            exit 1
        fi
    )
fi

echo
echo "All builds completed."
echo "Binaries and checksums: $OUTDIR/"
