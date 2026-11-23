#!/bin/sh
set -eu
: "${DATABASE_URL:?DATABASE_URL is required}"
export GOOSE_DRIVER=postgres
export GOOSE_DBSTRING="$DATABASE_URL"
exec goose -dir /app/migrations up
