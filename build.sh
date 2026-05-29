#!/usr/bin/env bash
# Convenience wrapper that delegates to the real script in scripts/

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/scripts"

if [[ -x "${SCRIPT_DIR}/build.sh" ]]; then
    exec "${SCRIPT_DIR}/build.sh" "$@"
else
    echo "scripts/build.sh not found or not executable"
    exit 1
fi
