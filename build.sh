#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
case "${1:-build}" in
    build) exec go build -o bin/store ./cmd ;;
    run) exec go run ./cmd ;;
    test) exec go test -p 1 ./... ;;
    *) echo "Usage: $0 {build|run|test}" >&2; exit 2 ;;
esac
