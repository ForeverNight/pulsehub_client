#!/usr/bin/env bash
set -euo pipefail

echo "Running Go linters..."

if command -v golangci-lint &>/dev/null; then
    echo "→ golangci-lint run ./src/..."
    golangci-lint run ./src/...
else
    echo "WARNING: golangci-lint not found in PATH."
    echo "  Install: https://golangci-lint.run/welcome/install/"
    echo "  Or: brew install golangci-lint / go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"
    echo ""
    echo "Falling back to basic checks (go vet + fmt)..."

    echo "→ go vet ./src/..."
    go vet ./src/...

    echo "→ Checking formatting..."
    bad_files=$(gofmt -l ./src || true)
    if [[ -n "$bad_files" ]]; then
        echo "The following files are not gofmt'd:"
        echo "$bad_files"
        exit 1
    fi
    echo "  Formatting OK"
fi

echo ""
echo "[OK] Linting passed."
