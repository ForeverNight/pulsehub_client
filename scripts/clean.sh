#!/usr/bin/env bash
set -euo pipefail

BIN_DIR="${1:-bin}"

echo "Cleaning ${BIN_DIR}..."

if [[ -d "${BIN_DIR}" ]]; then
    rm -rf "${BIN_DIR:?}"/*
    echo "[OK] Cleaned ${BIN_DIR}"
else
    echo "[OK] ${BIN_DIR} did not exist."
fi

# Clean old root-level binaries if any
rm -f pulse pulse.exe pulse-* pulsehub-client pulsehub-client.exe pulsehub-client-* 2>/dev/null || true
