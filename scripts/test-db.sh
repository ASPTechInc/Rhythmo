#!/bin/bash

# Purpose:
# Tests the CLI and web application against the real tables: PostgreSQL with scripts/init.sql.
# It uses a temporary database in Docker, separate from the development one.

# Usage:
# ./scripts/test-db.sh

set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

source ./scripts/temp-db.sh

echo "Testing the web application on PostgreSQL..."
# 'validate' makes the application fail to start if its classes do not match the tables
(cd web && SPRING_DATASOURCE_URL="jdbc:postgresql://$DB_HOST:$DB_PORT/$DB_NAME" \
  SPRING_DATASOURCE_USERNAME="$DB_USER" SPRING_DATASOURCE_PASSWORD="$DB_PASSWORD" \
  SPRING_JPA_HIBERNATE_DDL_AUTO=validate \
  ./mvnw -B -ntp -q ${MAVEN_ARGS:-} test -Dtest=HabitApiTests,RhythmoApplicationTests)

echo "Testing the CLI on PostgreSQL..."
(cd cli && go test -count=1 ./db)

echo "The CLI and web application work with scripts/init.sql."
