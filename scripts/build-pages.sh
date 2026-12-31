#!/bin/bash

# Purpose:
# Builds the public website for GitHub Pages in dist/pages. It is the web application's own page,
# plus web/pages/local-store.js, which keeps habits in the browser instead of a database and
# web/pages/lock.js, which can protect them with a password.

# Usage:
# ./scripts/build-pages.sh
# NO_UPDATES=1 ./scripts/build-pages.sh    (leaves out the update feature)

# Try it at http://localhost:8000:
# python3 -m http.server 8000 --bind 127.0.0.1 --directory dist/pages

set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

RESOURCES=web/src/main/resources
OUTPUT=dist/pages
VERSION="${VERSION:-$(git describe --tags --always 2>/dev/null || echo development)}"

rm -rf "$OUTPUT"
mkdir -p "$OUTPUT/about"
cp -R "$RESOURCES/static/." "$OUTPUT/"
cp web/pages/local-store.js web/pages/lock.js "$OUTPUT/"
cp CHANGELOG.md PRIVACY_POLICY.md "$OUTPUT/about/"
cp LICENSE "$OUTPUT/about/LICENSE.txt"
printf '{"version": "%s"}\n' "${VERSION#v}" > "$OUTPUT/about/version.json"

# Thymeleaf's th: attributes are only for the web application
sed -e 's#^\( *\)<script src="app.js"></script>#\1<script src="local-store.js"></script>\n&#' \
  -e 's#^\( *\)<script src="settings.js"></script>#&\n\1<script src="lock.js"></script>#' \
  -e 's# th:[a-z]*="[^"]*"##g' "$RESOURCES/templates/index.html" > "$OUTPUT/index.html"
if [ -n "${NO_UPDATES:-}" ]; then
  rm "$OUTPUT/updates.js"
  sed -i.bak '/src="updates.js"/d' "$OUTPUT/index.html" && rm "$OUTPUT/index.html.bak"
fi

for script in local-store.js lock.js; do
  if ! grep -q "src=\"$script\"" "$OUTPUT/index.html"; then
    echo "Could not add $script to index.html. Have its script tags changed?"
    exit 1
  fi
done

# The service worker changes whenever any file does, which is how browsers notice a new version
files=$(cd "$OUTPUT" && find . -type f ! -name index.html | LC_ALL=C sort | sed 's#^\./##')
if command -v sha256sum >/dev/null; then hash=sha256sum; else hash="shasum -a 256"; fi
version=$(cd "$OUTPUT" && for file in index.html $files; do echo "$file"; cat "$file"; done | $hash | cut -c 1-12)
list=$(printf "'%s', " ./ $files)
sed -e "s#__VERSION__#$version#" -e "s#__FILES__#[${list%, }]#" web/pages/service-worker.js > "$OUTPUT/service-worker.js"
echo "Built the website in $OUTPUT."
