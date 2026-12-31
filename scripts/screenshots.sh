#!/bin/bash

# Purpose:
# Takes every screenshot in the README by running the website, the web application's REST API and the CLI
# with example habits in a temporary database. They are saved in assets/screenshots.

# Usage (needs Docker, jq, Node.js 22 and Chrome or Chromium; build the web application first with make web):
# ./scripts/screenshots.sh

set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

export API=http://localhost:8080
jars=(web/target/rhythmo-web-*.jar)
if [ ! -f "${jars[0]}" ]; then echo "The web application has not been built. Run: make web"; exit 1; fi
if (exec 3<>/dev/tcp/127.0.0.1/8080) 2>/dev/null; then echo "Port 8080 is in use. Stop that program first."; exit 1; fi

source ./scripts/temp-db.sh
work=$(mktemp -d)
java -jar "${jars[0]}" > "$work/web.log" 2>&1 &
web=$!
trap 'kill "$web" 2>/dev/null || true; docker rm -f -v "$NAME" >/dev/null 2>&1 || true; rm -rf "$work"' EXIT

(cd cli && go build -o "$work/rhythmo-cli" .)
# The settings show the version from the changelog, as they do in a release
VERSION=$(sed -n 's/^# \[v\([0-9.]*\)\].*/\1/p' CHANGELOG.md | head -n 1) ./scripts/build-pages.sh
for _ in $(seq 60); do curl -sf -o /dev/null "$API/api/habits" && break; sleep 1; done
curl -sf -o /dev/null "$API/api/habits" || { tail -20 "$work/web.log"; exit 1; }

# The CLI uses the database directly
API_URL="" CLI_FOLDER="$work" node scripts/screenshots.mjs
