#!/data/data/com.termux/files/usr/bin/bash

set -euo pipefail

ROOT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)"


# Verify Termux environment

if [[ -z "${PREFIX:-}" || "$PREFIX" != *"/com.termux/files/usr" ]]; then
    echo "Error: this script is intended for Termux." >&2
    echo "Use ./test.sh on Linux/macOS instead." >&2
    exit 1
fi


# Dependency checks

missing=()

for cmd in go mktemp grep find chmod rm cp mkdir; do
    if ! command -v "$cmd" >/dev/null 2>&1; then
        missing+=("$cmd")
    fi
done

if ((${#missing[@]} > 0)); then
    echo "Missing required commands:" >&2

    for cmd in "${missing[@]}"; do
        echo "  $cmd" >&2
    done

    echo >&2
    echo "Install Go and the required utilities using pkg." >&2

    exit 1
fi


# Termux temporary directory

export TMPDIR="${TMPDIR:-$PREFIX/tmp}"

mkdir -p "$TMPDIR"


# Execute shared test suite

echo "Running Runstash tests on Termux..."
echo

exec "$PREFIX/bin/bash" "$ROOT_DIR/test.sh" "$@"
