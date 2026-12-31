#!/bin/bash
# SPDX-FileCopyrightText: 2026-2027 ASPTechnologies Incorporation
# SPDX-License-Identifier: MIT

# Purpose:
# This script fails if a dependency that Rhythmo ships does not have
# a free and open-source licence. Test dependencies are not checked.

# Usage:
# ./scripts/foss_audit.sh

set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

echo "Checking Go CLI dependencies..."
(cd cli && go run github.com/google/go-licenses/v2@v2.0.1 check . \
  --ignore github.com/ASPTechInc/Rhythmo \
  --disallowed_types=forbidden,restricted,unknown)

echo "Checking web application dependencies..."
(cd web && ./mvnw -B -ntp -q org.codehaus.mojo:license-maven-plugin:2.11.0:add-third-party \
  -Dlicense.excludedScopes=test)

report="web/target/generated-sources/license/THIRD-PARTY.txt"
foss='Apache|MIT|BSD|Eclipse|EPL|EDL|LGPL|GPL|GNU|MPL|Mozilla|CC0|Public Domain'

# Each dependency is listed as: (Licence) (Another licence) Name (group:artifact:version - URL)
dependencies=$(grep -E '^ +\(' "$report" || true)
if [[ -z "$dependencies" ]]; then
  echo "No dependencies found in $report"
  exit 1
fi

failed=0
while IFS= read -r line; do
  licences=$(grep -oE '^ +(\([^)]*\) )+' <<<"$line" || true)
  if ! grep -qE "$foss" <<<"$licences"; then
    echo "Not a recognised FOSS licence:$line"
    failed=1
  fi
done <<<"$dependencies"

if [[ $failed -ne 0 ]]; then exit 1; fi
echo "All $(wc -l <<<"$dependencies") web application dependencies and all CLI dependencies are FOSS."
