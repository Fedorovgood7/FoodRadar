#!/usr/bin/env bash
# Isolated disposable PostgreSQL, no host ports and no user data.
set -euo pipefail
id=$(docker run --rm --network none --tmpfs /var/lib/postgresql/data -d -e POSTGRES_HOST_AUTH_METHOD=trust postgres:17-alpine)
trap 'docker stop "$id" >/dev/null' EXIT
db(){ docker exec -i "$id" "$@"; }
for _ in {1..45}; do
  if db pg_isready -U postgres -h 127.0.0.1 >/dev/null; then break; fi
  sleep 1
done
db createdb -U postgres foodradar
for file in backend/migrations/*.up.sql; do
  db psql -v ON_ERROR_STOP=1 -U postgres -d foodradar < "$file" >/dev/null
done
db pg_dump -U postgres -Fc foodradar | db pg_restore -U postgres --exit-on-error -d postgres
test "$(db psql -U postgres -d postgres -Atc "SELECT count(*) FROM ingredients")" -ge 22
echo "PostgreSQL restore OK"
