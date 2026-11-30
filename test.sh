#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)"
cd "$ROOT_DIR"


# Dependency checks

for cmd in go mktemp grep find chmod rm cp mkdir cat; do
    if ! command -v "$cmd" >/dev/null 2>&1; then
        echo "Error: missing required command: $cmd" >&2
        exit 1
    fi
done

if [[ ! -f go.mod || ! -d src ]]; then
    echo "Error: go.mod and src/ must exist." >&2
    exit 1
fi


# Temporary test environment

TMP_ROOT="${TMPDIR:-/tmp}"

mkdir -p "$TMP_ROOT"

TEST_ROOT="$(mktemp -d "$TMP_ROOT/runstash-test.XXXXXX")"

cleanup() {
    if [[ -n "${KEEP:-}" ]]; then
        echo
        echo "Keeping test directory: $TEST_ROOT" >&2
        return
    fi

    chmod -R u+w "$TEST_ROOT" 2>/dev/null || true
    rm -rf "$TEST_ROOT"
}

trap cleanup EXIT

export HOME="$TEST_ROOT/home"
export XDG_CONFIG_HOME="$TEST_ROOT/xdg"

mkdir -p "$HOME" "$XDG_CONFIG_HOME"

export GIT_CONFIG_NOSYSTEM=1


# Platform-specific configuration paths

GOOS_TARGET="$(go env GOOS)"

CONFIG_BASE="$XDG_CONFIG_HOME"

if [[ "$GOOS_TARGET" == "windows" ]]; then
    if ! command -v cygpath >/dev/null 2>&1; then
        echo "Error: cygpath is required for Windows testing." >&2
        exit 1
    fi

    CONFIG_BASE="$TEST_ROOT/appdata"
    mkdir -p "$CONFIG_BASE"

    export APPDATA
    APPDATA="$(cygpath -w "$CONFIG_BASE")"
fi

CONFIG_DIR="$CONFIG_BASE/runstash"
CONFIG_FILE="$CONFIG_DIR/config.toml"
SCRIPTS="$CONFIG_DIR/scripts"


# Test utilities

PASS=0
FAIL=0

ok() {
    PASS=$((PASS + 1))
    printf 'ok   %s\n' "$1"
}

not_ok() {
    FAIL=$((FAIL + 1))
    printf 'FAIL %s\n' "$1"

    if [[ -n "${2:-}" ]]; then
        printf '     %s\n' "$2"
    fi
}

assert_file() {
    if [[ -f "$2" ]]; then
        ok "$1"
    else
        not_ok "$1" "Missing file: $2"
    fi
}

assert_dir() {
    if [[ -d "$2" ]]; then
        ok "$1"
    else
        not_ok "$1" "Missing directory: $2"
    fi
}

assert_contains() {
    if [[ "$2" == *"$3"* ]]; then
        ok "$1"
    else
        not_ok "$1" "Expected to find: $3"
    fi
}

assert_equals() {
    if [[ "$2" == "$3" ]]; then
        ok "$1"
    else
        not_ok "$1" "Expected '$3', got '$2'"
    fi
}


# Go unit tests

echo
echo "Running Go unit tests..."

go test ./...


# Build temporary Runstash binary

echo
echo "Building temporary Runstash binary..."

BIN="$TEST_ROOT/runstash"

if [[ "$GOOS_TARGET" == "windows" ]]; then
    BIN+=".exe"
fi

go build -trimpath -buildvcs=false -o "$BIN" ./src


# First-use initialization tests

run_first_use_test() {
    local label="$1"
    local expected_status="$2"
    shift 2

    local output
    local status=0

    rm -rf "$CONFIG_DIR"

    echo
    echo "Testing first use: $label..."

    if output="$("$BIN" "$@" 2>&1)"; then
        status=0
    else
        status=$?
    fi

    assert_equals "$label exit status" "$status" "$expected_status"

    assert_file "$label config creation" "$CONFIG_FILE"

    assert_dir "$label scripts directory creation" "$SCRIPTS"
}

echo
echo "Testing first-use initialization..."

run_first_use_test "short help flag" 0 -h

run_first_use_test "long help flag" 0 --help

run_first_use_test "short version flag" 0 -v

run_first_use_test "long version flag" 0 --version

run_first_use_test "version command" 0 version

run_first_use_test "bare invocation" 0

run_first_use_test "completion command" 0 completion bash

run_first_use_test "missing script invocation" 1 runstash-test-nonexistent-script


# Build a cross-platform test executable

echo
echo "Building test helper executable..."

HELPER_SOURCE="$TEST_ROOT/helper.go"

HELPER_NAME="echo"

if [[ "$GOOS_TARGET" == "windows" ]]; then
    HELPER_NAME+=".exe"
fi

HELPER="$TEST_ROOT/$HELPER_NAME"

cat > "$HELPER_SOURCE" <<'EOF'
package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	for _, arg := range os.Args[1:] {
		fmt.Printf("arg=<%s>\n", arg)
	}

	if value := os.Getenv("RUNSTASH_TEST_EXIT_CODE"); value != "" {
		code, err := strconv.Atoi(value)
		if err != nil {
			os.Exit(99)
		}

		os.Exit(code)
	}
}
EOF

go build -trimpath -o "$HELPER" "$HELPER_SOURCE"


# Prepare temporary scripts

echo
echo "Preparing temporary scripts..."

mkdir -p "$SCRIPTS/git/linux"

STATUS_NAME="status"

if [[ "$GOOS_TARGET" == "windows" ]]; then
    STATUS_NAME+=".exe"
fi

cp "$HELPER" "$SCRIPTS/$HELPER_NAME"
cp "$HELPER" "$SCRIPTS/git/linux/$STATUS_NAME"

chmod +x "$SCRIPTS/$HELPER_NAME"
chmod +x "$SCRIPTS/git/linux/$STATUS_NAME"

assert_file "root test script" "$SCRIPTS/$HELPER_NAME"
assert_file "recursive test script" "$SCRIPTS/git/linux/$STATUS_NAME"


# CLI tests

echo
echo "Testing CLI..."

out="$("$BIN" --version 2>&1)"

assert_contains "version flag" "$out" "Runstash"

out="$("$BIN" -v 2>&1)"

assert_contains "short version flag" "$out" "Runstash"

out="$("$BIN" version 2>&1)"

assert_contains "version command" "$out" "Commit:"
assert_contains "version build date" "$out" "Built:"

out="$("$BIN" --help 2>&1)"

assert_contains "help output" "$out" "Usage:"
assert_contains "help script examples" "$out" "runstash backup"

examples_count="$(printf '%s\n' "$out" | grep -c '^Examples:$' || true)"

assert_equals "help has one Examples section" "$examples_count" "1"


# Shell completion tests

echo
echo "Testing shell completions..."

out="$("$BIN" completion bash 2>&1)"

assert_contains "Bash completion generation" "$out" "runstash"

out="$("$BIN" completion zsh 2>&1)"

assert_contains "Zsh completion generation" "$out" "runstash"

out="$("$BIN" completion fish 2>&1)"

assert_contains "Fish completion generation" "$out" "runstash"


# Root-level script execution

echo
echo "Testing root-level script execution..."

out="$("$BIN" echo -- --force "two words" 2>&1)"

assert_contains "root script execution" "$out" "arg=<--force>"

assert_contains "argument with spaces" "$out" "arg=<two words>"


# Recursive script execution

echo
echo "Testing recursive script execution..."

out="$("$BIN" git linux status -- --verbose 2>&1)"

assert_contains "recursive script execution" "$out" "arg=<--verbose>"


# Configuration tests

echo
echo "Testing configuration..."

assert_file "automatic TOML config creation" "$CONFIG_FILE"

assert_dir "default scripts directory" "$SCRIPTS"

config_content="$(cat "$CONFIG_FILE")"

assert_contains "config contains scripts_folder" "$config_content" "scripts_folder"


# Exit-code propagation

echo
echo "Testing process exit codes..."

set +e

RUNSTASH_TEST_EXIT_CODE=7 "$BIN" echo -- exit-test >/dev/null 2>&1

exit_code=$?

set -e

assert_equals "script exit code propagation" "$exit_code" "7"


# Missing script

echo
echo "Testing error handling..."

if "$BIN" nonexistent-script >/dev/null 2>&1; then
    not_ok "missing script rejection"
else
    ok "missing script rejection"
fi


# Manual pages

echo
echo "Testing man-page generation..."

MAN_DIR="$TEST_ROOT/man"

if "$BIN" man "$MAN_DIR" >/dev/null 2>&1; then
    man_file="$(find "$MAN_DIR" -type f -name '*.1' -print -quit)"

    if [[ -n "$man_file" ]]; then
        ok "man pages generated"
    else
        not_ok "man pages generated" "No .1 files found"
    fi
else
    not_ok "man page generation"
fi


# Summary

echo
echo "================================"
printf 'Passed: %d\n' "$PASS"
printf 'Failed: %d\n' "$FAIL"
echo "================================"

[[ "$FAIL" -eq 0 ]]
