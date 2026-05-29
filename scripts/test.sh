#!/usr/bin/env bash
set -euo pipefail

VERBOSE=0
COVER=0
RACE=0

while [[ $# -gt 0 ]]; do
    case "$1" in
        -v|--verbose) VERBOSE=1; shift ;;
        --cover)      COVER=1; shift ;;
        --race)       RACE=1; shift ;;
        *)            echo "Unknown option: $1"; exit 1 ;;
    esac
done

# Note: we don't pass -v to the script name itself to avoid PowerShell common param conflicts on Windows


echo "Running tests..."

args=(./src/...)
[[ $VERBOSE -eq 1 ]] && args+=(-v)
[[ $COVER -eq 1 ]] && args+=(-cover -coverprofile=coverage.out)
[[ $RACE -eq 1 ]] && args+=(-race)

echo "→ go test ${args[*]}"
go test "${args[@]}"

if [[ $COVER -eq 1 && -f coverage.out ]]; then
    echo ""
    echo "Coverage report written to coverage.out"
    echo "View with: go tool cover -html=coverage.out"
fi

echo ""
echo "[OK] All tests passed."
