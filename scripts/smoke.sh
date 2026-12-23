#!/bin/sh
set -eu
api=${API_URL:-http://127.0.0.1:8080}
web=${WEB_URL:-http://127.0.0.1:3000}
curl -fsS "$api/healthz"
curl -fsS "$api/readyz"
result=$(curl -fsSG --data-urlencode 'query=мол' "$api/api/v1/ingredients")
echo "$result" | grep -q '"name":"Молоко"'
page=$(curl -fsSG --data-urlencode 'q=мол' "$web/")
echo "$page" | grep -q 'Молоко'
if echo "$page" | grep -q 'Томаты'; then
  echo 'Фильтр не применён' >&2
  exit 1
fi
echo 'FoodRadar OK'
