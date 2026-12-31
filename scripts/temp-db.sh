#!/bin/bash

# Purpose:
# Starts a temporary PostgreSQL database with the project's tables and sample data and removes it
# when the script that uses it ends. It is separate from the development database.

# Usage, from the project root in another script:
# source ./scripts/temp-db.sh

export NAME="rhythmo_test_db_$$"
export DB_HOST=127.0.0.1 DB_PORT="${TEST_DB_PORT:-5434}" DB_USER=rhythmo_test DB_PASSWORD=test DB_NAME=rhythmo_test

if (exec 3<>"/dev/tcp/127.0.0.1/$DB_PORT") 2>/dev/null; then
  echo "Port $DB_PORT is already used by another program. Choose another with TEST_DB_PORT."
  exit 1
fi

# The same network setup as scripts/start-db.sh
if [ "$(uname -s)" = "Linux" ]; then
  network=(--network host -e "PGPORT=$DB_PORT")
  options=(-c listen_addresses=127.0.0.1)
else
  network=(-p "127.0.0.1:$DB_PORT:5432")
  options=()
fi

trap 'docker rm -f -v "$NAME" >/dev/null 2>&1 || true' EXIT
docker run -d --name "$NAME" "${network[@]}" --tmpfs /var/lib/postgresql \
  -e POSTGRES_USER="$DB_USER" -e POSTGRES_PASSWORD="$DB_PASSWORD" -e POSTGRES_DB="$DB_NAME" \
  -v "$PWD/scripts/init.sql:/docker-entrypoint-initdb.d/init.sql:ro" \
  -v "$PWD/scripts/sample-data.sql:/docker-entrypoint-initdb.d/sample-data.sql:ro" \
  postgres:19-alpine postgres ${options[@]+"${options[@]}"} >/dev/null

ready=false
for _ in $(seq 60); do
  if docker exec "$NAME" pg_isready -q -h 127.0.0.1 -U "$DB_USER" -d "$DB_NAME" 2>/dev/null; then
    ready=true
    break
  fi
  sleep 1
done
if [ "$ready" = false ]; then
  docker logs --tail 20 "$NAME"
  exit 1
fi
