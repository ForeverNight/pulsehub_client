#!/usr/bin/env bash
#
# Build script for PulseHub Client (Unix)
#
# Usage:
#   ./scripts/build.sh                    # release for current platform
#   ./scripts/build.sh debug              # debug build (symbols + no opts)
#   ./scripts/build.sh linux amd64        # cross compile
#   ./scripts/build.sh debug linux arm64

set -euo pipefail

APP_NAME="pulse"
SRC_PKG="./src/cmd/pulsehub-client"
BIN_DIR="${BIN_DIR:-bin}"

CONFIG="release"
GOOS_TARGET=""
GOARCH_TARGET=""

# Simple argument parsing
while [[ $# -gt 0 ]]; do
    case "$1" in
        debug|Debug)
            CONFIG="debug"
            shift
            ;;
        release|Release)
            CONFIG="release"
            shift
            ;;
        clean)
            CLEAN=1
            shift
            ;;
        *)
            if [[ -z "$GOOS_TARGET" ]]; then
                GOOS_TARGET="$1"
            elif [[ -z "$GOARCH_TARGET" ]]; then
                GOARCH_TARGET="$1"
            fi
            shift
            ;;
    esac
done

# Defaults
GOOS_TARGET="${GOOS_TARGET:-$(go env GOOS 2>/dev/null || echo linux)}"
GOARCH_TARGET="${GOARCH_TARGET:-$(go env GOARCH 2>/dev/null || echo amd64)}"

IS_WINDOWS=0
[[ "$GOOS_TARGET" == "windows" ]] && IS_WINDOWS=1

EXT=""
[[ $IS_WINDOWS -eq 1 ]] && EXT=".exe"

# Output name
if [[ "$CONFIG" == "debug" ]]; then
    if [[ "$GOOS_TARGET" == "windows" && "$GOARCH_TARGET" == "amd64" ]]; then
        OUT_NAME="${APP_NAME}-debug${EXT}"
    else
        OUT_NAME="${APP_NAME}-debug-${GOOS_TARGET}-${GOARCH_TARGET}${EXT}"
    fi
else
    if [[ "$GOOS_TARGET" == "windows" && "$GOARCH_TARGET" == "amd64" ]]; then
        OUT_NAME="${APP_NAME}${EXT}"
    else
        OUT_NAME="${APP_NAME}-${GOOS_TARGET}-${GOARCH_TARGET}${EXT}"
    fi
fi

OUT_PATH="${BIN_DIR}/${OUT_NAME}"

mkdir -p "${BIN_DIR}"

if [[ "${CLEAN:-0}" == "1" ]]; then
    echo "Cleaning ${BIN_DIR}..."
    rm -rf "${BIN_DIR:?}"/*
fi

echo "Building ${APP_NAME} (${CONFIG}) for ${GOOS_TARGET}/${GOARCH_TARGET}..."
echo "Output: ${OUT_PATH}"

export CGO_ENABLED=0
export GOOS="${GOOS_TARGET}"
export GOARCH="${GOARCH_TARGET}"

LDFLAGS=()
GCFLAGS=()

if [[ "$CONFIG" == "release" ]]; then
    LDFLAGS=("-s" "-w")
    TRIMPATH="-trimpath"
else
    GCFLAGS=("all=-N -l")
    echo "  (debug build: symbols retained, optimizations disabled)"
    TRIMPATH=""
fi

# shellcheck disable=SC2086
go build \
    ${TRIMPATH} \
    -ldflags="${LDFLAGS[*]}" \
    ${GCFLAGS:+-gcflags="${GCFLAGS[*]}"} \
    -o "${OUT_PATH}" \
    "${SRC_PKG}"

echo ""
echo "[OK] Build complete: ${OUT_PATH}"
echo ""
ls -lh "${BIN_DIR}/"
