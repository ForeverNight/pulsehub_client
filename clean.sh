#!/usr/bin/env bash
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/scripts"
exec "${SCRIPT_DIR}/clean.sh" "$@"
