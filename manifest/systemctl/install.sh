#!/bin/sh

set -e

SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
cd "$SCRIPT_DIR"

chmod +x -R ./bin/

exec ./bin/nmqctl install nmq \
  --script-dir "$SCRIPT_DIR" \
  --bin "$SCRIPT_DIR/bin/nmq" \
  --nmqctl-bin "$SCRIPT_DIR/bin/nmqctl" \
  --rqlite-bin "$SCRIPT_DIR/bin/rqlite" \
  --rqlited-bin "$SCRIPT_DIR/bin/rqlited" \
  --rqlite-template "$SCRIPT_DIR/systemctl/rqlite@.service.tmpl" \
  "$@"

