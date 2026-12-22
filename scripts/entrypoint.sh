#!/bin/sh
set -eu
if [ "${1:-serve}" = serve ]; then
  sh /app/install-layout.sh /app/frontend-dist "${TONKAGO_DATA_DIR:-/data}/static"
fi
exec /app/tonkago "$@"
