#!/bin/sh
set -e

./greenport &
app=$!
trap 'kill -TERM "$app"' TERM INT

if [ "${SEED_TEST_DATA:-false}" = "true" ]; then
  # wait until the app has created the schema
  until sqlite3 "$GREENPORT_DB" "SELECT 1 FROM organizers LIMIT 1" >/dev/null 2>&1; do
    kill -0 "$app" 2>/dev/null || exit 1
    sleep 0.5
  done
  # both files are idempotent (ON CONFLICT ... DO NOTHING)
  sqlite3 "$GREENPORT_DB" < test.sql
  sqlite3 "$GREENPORT_DB" < dummy.sql
fi

wait "$app"
