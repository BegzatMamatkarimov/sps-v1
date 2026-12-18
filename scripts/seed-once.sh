#!/bin/bash
# Loads the demo data into the docker compose database once: when the users table is empty.
# `make up` calls it after the stack is healthy. APP_ENV must be development (the seed refuses to run in production).
set -eu
cd "$(dirname "$0")/.."
count="$(docker compose exec -T db psql -U sps -d sps -tAc 'select count(*) from users' | tr -d '[:space:]')"
if [ "$count" = "0" ]; then
  echo "seeding the demo data..."
  docker compose exec -T api sh -c 'api seed'
else
  echo "the database already has data ($count users): not seeding"
fi
