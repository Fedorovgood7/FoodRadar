#!/usr/bin/env bash
set -euo pipefail
umask 077
cd "$(dirname "$0")/.."
root="${FOODRADAR_ROOT:-$HOME/foodradar}"
envfile="$root/production.env"
[[ -f "$envfile" ]] || { echo 'Missing production.env' >&2; exit 1; }
mkdir -p "$root/backups"
exec 9>"$root/release.lock"
flock -n 9
dc(){ docker compose --env-file "$envfile" -p foodradar-prod -f compose.yaml -f deploy/production.yaml "$@"; }
dc config -q
for name in SMTP_ADDR SMTP_USER SMTP_PASSWORD SMTP_FROM; do
  grep -q "^${name}=." "$envfile" || { echo "Missing $name" >&2; exit 1; }
done
domain=$(sed -n 's/^DOMAIN=//p' "$envfile")
password=$(sed -n 's/^APP_PASSWORD=//p' "$envfile")
[[ $domain =~ ^[a-zA-Z0-9.-]+$ && $password =~ ^[0-9a-f]{64}$ ]]
dc build api web
dc up -d --wait db
backup="$root/backups/$(date -u +%Y%m%dT%H%M%SZ).dump"
dc exec -T db pg_dump -U foodradar -Fc foodradar > "$backup.tmp"
dc exec -T db pg_restore --list < "$backup.tmp" >/dev/null
mv "$backup.tmp" "$backup"
dc run --rm --no-deps migrate
dc exec -T db psql -v ON_ERROR_STOP=1 -U foodradar -d foodradar <<SQL
SELECT 'CREATE ROLE foodradar_app LOGIN' WHERE NOT EXISTS
 (SELECT FROM pg_roles WHERE rolname='foodradar_app') \gexec
ALTER ROLE foodradar_app PASSWORD '$password';
GRANT USAGE ON SCHEMA public TO foodradar_app;
GRANT SELECT ON ingredients TO foodradar_app;
GRANT SELECT,INSERT,UPDATE,DELETE ON users,sessions,email_tokens,pantry_lots,shopping_lists,shopping_items,pantry_minimums,nutrition_entries,nutrition_goals TO foodradar_app;
GRANT USAGE ON ALL SEQUENCES IN SCHEMA public TO foodradar_app;
SQL
dc up -d --no-deps --wait --wait-timeout 120 api
dc up -d --no-deps --wait --wait-timeout 120 web
dc up -d --no-deps --force-recreate edge
curl --retry 12 --retry-all-errors --retry-delay 5 --max-time 12 -fsS "https://$domain/api/v1/recipes" >/dev/null
curl -fsS --max-time 15 "https://$domain/" >/dev/null
ln -sfn "$PWD" "$root/current"
