#!/bin/bash

# Purpose:
# Starts a PostgreSQL container for development and waits until it is ready.
# It needs Docker, but not the Compose plugin. Running it again is safe: the
# data is kept in the Docker volume 'rhythmo_dev_db'.

# Usage:
# ./scripts/start-db.sh

# Stop it:
# docker stop rhythmo_dev_db

set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

NAME=rhythmo_dev_db

# Read a setting from .env or use the default
setting() {
  local value=""
  if [ -f .env ]; then
    value=$(sed -n "s/^$1=//p" .env | tail -n 1 | tr -d "\r\"'")
  fi
  echo "${value:-$2}"
}

PORT=$(setting DB_PORT 5433)
DB_USER=$(setting DB_USER rhythmo_user)
DB_NAME=$(setting DB_NAME rhythmo_db)
POSTGRES_PASSWORD=$(setting DB_PASSWORD password)
export POSTGRES_PASSWORD

is_ready() {
  # Checks over TCP, because the setup phase only listens on a socket
  docker exec "$NAME" pg_isready -q -h 127.0.0.1 -U "$DB_USER" -d "$DB_NAME" 2>/dev/null
}

if [ -z "$(docker ps -q --filter "name=^$NAME\$")" ]; then
  if (exec 3<>"/dev/tcp/127.0.0.1/$PORT") 2>/dev/null; then
    echo "Port $PORT is already used by another program. Set a different DB_PORT in .env."
    exit 1
  fi
  docker rm "$NAME" >/dev/null 2>&1 || true # Recreate it, so that changes to .env apply

  # On Linux, share the host's network: a VPN can block Docker's published ports.
  if [ "$(uname -s)" = "Linux" ]; then
    network=(--network host -e "PGPORT=$PORT")
    options=(-c listen_addresses=127.0.0.1)
  else
    network=(-p "127.0.0.1:$PORT:5432")
    options=()
  fi

  docker run -d --name "$NAME" "${network[@]}" \
    -e POSTGRES_USER="$DB_USER" -e POSTGRES_PASSWORD -e POSTGRES_DB="$DB_NAME" \
    -v rhythmo_dev_db:/var/lib/postgresql \
    -v "$PWD/scripts/init.sql:/docker-entrypoint-initdb.d/init.sql:ro" \
    -v "$PWD/scripts/sample-data.sql:/docker-entrypoint-initdb.d/sample-data.sql:ro" \
    postgres:19-alpine postgres ${options[@]+"${options[@]}"} >/dev/null
fi

for _ in $(seq 60); do
  if is_ready; then
    echo "PostgreSQL is ready on port $PORT."
    exit 0
  fi
  sleep 1
done

echo "PostgreSQL did not start. Its last messages were:"
docker logs --tail 20 "$NAME"
exit 1
