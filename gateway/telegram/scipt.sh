#!/bin/bash

set -e

TELEGRAM_DIR="$(cd "$(dirname "$0")" && pwd)"
ROOT_DIR="$(cd "$TELEGRAM_DIR/../.." && pwd)"

export PYTHONPATH="$ROOT_DIR:$TELEGRAM_DIR/contract/proto"

exec "$TELEGRAM_DIR/venv/bin/python" \
    -m gateway.telegram.main