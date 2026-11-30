#!/usr/bin/env bash

set -euo pipefail

ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)"
cd "$ROOT"


# Project metadata

if [[ -z "${VERSION:-}" ]]; then
    if [[ ! -f VERSION ]]; then
        echo "Error: VERSION file not found." >&2
        exit 1
    fi

    VERSION="$(tr -d '[:space:]' < VERSION)"
fi

if [[ -z "$VERSION" ]]; then
    echo "Error: VERSION must not be empty." >&2
    exit 1
fi

COMMIT="${COMMIT:-$(git rev-parse --short HEAD 2>/dev/null || echo unknown)}"
BUILD_DATE="${BUILD_DATE:-$(date -u +%Y-%m-%dT%H:%M:%SZ)}"

MODULE="github.com/SmileLulz/runstash"
NFPM_VERSION="v2.49.0"

NATIVE_ARCH="$(go env GOARCH)"

case "$NATIVE_ARCH" in
    amd64) NFPM_ARCH="amd64" ;;
    arm64) NFPM_ARCH="arm64" ;;
    arm)   NFPM_ARCH="armv7" ;;
    *)     NFPM_ARCH="$NATIVE_ARCH" ;;
esac

LDFLAGS="-s -w"
LDFLAGS+=" -X ${MODULE}/src/cmd.Version=${VERSION}"
LDFLAGS+=" -X ${MODULE}/src/cmd.Commit=${COMMIT}"
LDFLAGS+=" -X ${MODULE}/src/cmd.BuildDate=${BUILD_DATE}"


# Helpers

usage() {
    cat <<EOF
Runstash build utility

Usage:
  ./build.sh <command> [arguments...]

Commands:
  go          Build for the current OS/architecture
  test        Run Go unit tests
  cross       Cross-compile all supported targets into ./dist
  linux       Build Linux targets
  darwin      Build macOS targets
  windows     Build Windows targets
  termux      Build Android/Termux (arm64)
  arch        Build an Arch Linux package (Linux only)
  deb         Build a Debian package
  rpm         Build an RPM package

Examples:
  ./build.sh go
  ./build.sh test
  ./build.sh cross
  ./build.sh linux
  ./build.sh termux

EOF
}

require_command() {
    if ! command -v "$1" >/dev/null 2>&1; then
        echo "Error: required command not found: $1" >&2
        exit 1
    fi
}


# Checksums

regen_checksums() {
    local outdir="${1:-dist}"
    local files=()

    [[ -d "$outdir" ]] || return 0

    for file in "$outdir"/*; do
        [[ -f "$file" ]] || continue
        [[ "$(basename "$file")" == "checksums.txt" ]] && continue

        files+=("$(basename "$file")")
    done

    ((${#files[@]} > 0)) || return 0

    (
        cd "$outdir"

        if command -v sha256sum >/dev/null 2>&1; then
            sha256sum -- "${files[@]}" > checksums.txt
        elif command -v shasum >/dev/null 2>&1; then
            shasum -a 256 "${files[@]}" > checksums.txt
        else
            echo "Warning: neither sha256sum nor shasum is available." >&2
        fi
    )
}


# Package assets

prepare_package_assets() {
    local asset_dir="$ROOT/build/package-assets"

    echo
    echo "Preparing package assets..."

    rm -rf "$asset_dir"

    mkdir -p \
        "$asset_dir/man" \
        "$asset_dir/completions"

    # Generate manual pages.
    ./runstash man "$asset_dir/man" >/dev/null

    # Generate shell completions.
    ./runstash completion bash \
        > "$asset_dir/completions/runstash.bash"

    ./runstash completion zsh \
        > "$asset_dir/completions/_runstash"

    ./runstash completion fish \
        > "$asset_dir/completions/runstash.fish"

    echo "Package assets prepared."
}


# Native build

run_go() {
    local target_os="${GOOS:-$(go env GOOS)}"
    local output="runstash"

    [[ "$target_os" == "windows" ]] && output="runstash.exe"

    echo "Building Runstash ${VERSION}..."

    CGO_ENABLED="${CGO_ENABLED:-0}" go build \
        -trimpath \
        -buildvcs=false \
        -ldflags "$LDFLAGS" \
        "$@" \
        -o "$output" \
        ./src

    echo
    echo "Build complete: ./$output"
}


# Unit tests

run_test() {
    echo "Running Go unit tests..."

    go test "$@" ./...
}


# Cross-compilation

build_targets() {
    local outdir="$1"
    shift

    mkdir -p "$outdir"

    for target in "$@"; do
        local os="${target%/*}"
        local arch="${target#*/}"
        local output="$outdir/runstash-${VERSION}-${os}-${arch}"

        [[ "$os" == "windows" ]] && output+=".exe"

        local envs=(
            "CGO_ENABLED=0"
            "GOOS=$os"
            "GOARCH=$arch"
        )

        [[ "$arch" == "arm" ]] && envs+=("GOARM=7")

        echo
        echo "Building $os/$arch -> $output"

        env "${envs[@]}" go build \
            -trimpath \
            -buildvcs=false \
            -ldflags "$LDFLAGS" \
            -o "$output" \
            ./src
    done

    regen_checksums "$outdir"
}

run_cross() {
    ./scripts/build-static-binaries.sh "${1:-dist}"
}

run_linux() {
    build_targets "${1:-dist}" \
        "linux/amd64" \
        "linux/arm64" \
        "linux/arm" \
        "linux/riscv64"
}

run_darwin() {
    build_targets "${1:-dist}" \
        "darwin/amd64" \
        "darwin/arm64"
}

run_windows() {
    build_targets "${1:-dist}" \
        "windows/amd64" \
        "windows/arm64"
}

run_termux() {
    build_targets "${1:-dist}" \
        "android/arm64"
}


# Arch Linux packaging

run_arch() {
    if [[ "$(uname -s)" != "Linux" ]]; then
        echo "Error: Arch packaging is Linux-only." >&2
        exit 1
    fi

    require_command makepkg

    if [[ ! -f packaging/arch/PKGBUILD ]]; then
        echo "Error: packaging/arch/PKGBUILD not found." >&2
        exit 1
    fi

    mkdir -p dist

    export PKGDEST="$ROOT/dist"

    echo
    echo "Building Arch package from working tree..."

    makepkg \
        --dir "$ROOT/packaging/arch" \
        --syncdeps \
        --cleanbuild \
        --clean \
        "$@"

    regen_checksums "$ROOT/dist"

    echo
    echo "Arch package build complete."
}


# DEB/RPM packaging

run_nfpm() {
    local package_type="$1"
    shift

    if [[ "$OS" != "Linux" ]]; then
        echo "Error: .$package_type packaging is Linux-only." >&2
        exit 1
    fi

    if [[ ! -f packaging/nfpm.yaml ]]; then
        echo "Error: packaging/nfpm.yaml not found." >&2
        exit 1
    fi

    GOOS=linux \
    GOARCH="$NATIVE_ARCH" \
    CGO_ENABLED=0 \
        run_go

    prepare_package_assets

    mkdir -p dist

    echo
    echo "Building .$package_type package for $NFPM_ARCH (v$VERSION)..."

    ARCH="$NFPM_ARCH" \
    VERSION="$VERSION" \
        go run github.com/goreleaser/nfpm/v2/cmd/nfpm@v2.49.0 pkg \
            --packager "$package_type" \
            --config packaging/nfpm.yaml \
            --target dist/

    regen_checksums "$ROOT/dist"

    echo
    echo ".$package_type package build complete."
}


# Command dispatch

if [[ $# -lt 1 ]]; then
    usage
    exit 1
fi

command="$1"
shift

case "$command" in
    -h|--help)
        usage
        exit 0
        ;;

    go)
        run_go "$@"
        ;;

    test)
        run_test "$@"
        ;;

    cross)
        run_cross "$@"
        ;;

    linux)
        run_linux "$@"
        ;;

    darwin)
        run_darwin "$@"
        ;;

    windows)
        run_windows "$@"
        ;;

    termux)
        run_termux "$@"
        ;;

    arch)
        run_arch "$@"
        ;;

    deb)
        run_nfpm deb "$@"
        ;;

    rpm)
        run_nfpm rpm "$@"
        ;;

    *)
        echo "Error: unknown command '$command'." >&2
        usage
        exit 1
        ;;
esac
