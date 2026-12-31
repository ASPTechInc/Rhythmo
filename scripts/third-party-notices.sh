#!/bin/bash
# SPDX-FileCopyrightText: 2026-2027 ASPTechnologies Incorporation
# SPDX-License-Identifier: MIT

# Purpose:
# Collects the licences and notices of every library inside the CLI and the web application's .jar into
# dist/THIRD_PARTY_NOTICES.txt. Most open-source licences require them to be passed on with a release.

# Usage (build the web application first, e.g. with make web):
# ./scripts/third-party-notices.sh

set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

OUTPUT="$PWD/dist/THIRD_PARTY_NOTICES.txt"
LINE="================================================================================"
work=$(mktemp -d)
trap 'chmod -R u+w "$work"; rm -rf "$work"' EXIT
mkdir -p dist

jars=(web/target/rhythmo-web-*.jar)
if [ ! -f "${jars[0]}" ]; then
  echo "The web application has not been built. Run: make web"
  exit 1
fi

# Prints a heading and a file
notice() { printf '\n%s\n%s\n%s\n\n' "$LINE" "$1" "$LINE"; cat "$2"; echo; }

echo "Collecting CLI licences..."
(cd cli && go run github.com/google/go-licenses/v2@v2.0.1 save . \
  --ignore github.com/ASPTechInc/Rhythmo --save_path "$work/go" 2>"$work/go.log") ||
  { cat "$work/go.log"; exit 1; }

echo "Collecting web application licences..."
(cd web && ./mvnw -B -ntp -q ${MAVEN_ARGS:-} org.codehaus.mojo:license-maven-plugin:2.11.0:add-third-party \
  -Dlicense.excludedScopes=test)
unzip -q "${jars[0]}" 'BOOT-INF/lib/*' -d "$work/jar"

{
  echo "Rhythmo includes the following third-party software."
  printf '\n%s\nCOMMAND-LINE INTERFACE\n%s\n' "$LINE" "$LINE"
  find "$work/go" -type f | LC_ALL=C sort | while IFS= read -r file; do
    notice "${file#"$work/go/"}" "$file"
  done

  printf '\n%s\nWEB APP\n%s\n\n' "$LINE" "$LINE"
  cat web/target/generated-sources/license/THIRD-PARTY.txt

  # Many libraries contain the same text, so print each one once
  for jar in "$work"/jar/BOOT-INF/lib/*.jar; do
    rm -rf "$work/one"
    unzip -q -o "$jar" -d "$work/one"
    find "$work/one" -type f \( -iname 'LICENSE*' -o -iname 'LICENCE*' -o -iname 'NOTICE*' \) \
      ! -name '*.class' | LC_ALL=C sort | while IFS= read -r file; do
      sum=$(sha256sum < "$file" | cut -d ' ' -f 1)
      if [ ! -e "$work/$sum" ]; then
        touch "$work/$sum"
        notice "$(basename "$jar"): ${file#"$work/one/"}" "$file"
      fi
    done
  done
} > "$OUTPUT"

echo "Saved dist/THIRD_PARTY_NOTICES.txt."
