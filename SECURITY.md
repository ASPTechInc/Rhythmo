# Security policy

## Supported versions

Security fixes are made on the `main` branch and included in the next release. Only the latest
release is supported.

## Reporting a vulnerability

If you discover a security issue, please report it privately and responsibly.

Use GitHub's private vulnerability reporting for this repository:
https://github.com/ASPTechInc/Rhythmo/security/advisories/new

Please do not open a public GitHub issue for security vulnerabilities.

## Known limitations

Rhythmo is in early development and is meant to run on your computer or a trusted network:

- The web application and REST API have no authentication. Anyone who can reach them can read, change and
  delete habits. They only accept connections from the same computer unless `SERVER_ADDRESS` is set.
- The web application uses plain HTTP. Put it behind a reverse proxy with HTTPS and a sign-in if others
  need access and add its domain name to `ALLOWED_HOSTS`. Other domain names are refused, so that a
  website cannot reach your habits by pointing its name at your computer.
- `rhythmo-cli update` checks downloads against the checksums in the same release. This finds damaged
  files, but not a release made by someone who has taken over the GitHub account. To check where a
  file was built, use `gh attestation verify <file> --repo ASPTechInc/Rhythmo`.
- Browsers share storage between all websites at `asptechinc.github.io`, so any other project published
  there could read the habits saved by the public website. Only publish code you trust there. The
  website's lock encrypts them, but does not stop harmful code at that address from changing the page
  and waiting for the password. Only a separate domain does.
- `docker-compose.yaml` and `application.properties` contain a default database password for local
  development. Change it anywhere else.
- `scripts/sample-data.sql` adds a sample user for development. Do not use it with real data.

## Scope

The most relevant issues are ones that could expose or corrupt stored habits or user details, for
example:

- SQL injection through the CLI or REST API
- encrypted backups or locked habits that can be read without their password
- script injection in pages served by the web application
- database passwords or other secrets appearing in logs, error messages or release files
- vulnerable dependencies that are shipped with the CLI, web application or Docker images

Issues that require access to the computer or database server running Rhythmo are generally out of
scope.

## What to include

When reporting, include:

- a clear description of the vulnerability
- steps to reproduce it
- the affected component (CLI, web application, API or Docker) and the version or commit
- potential impact
- any suggested mitigation or fix

Please do not include real passwords or personal data.

## Response expectations

We aim to acknowledge valid reports within 5 business days and to provide a
clear remediation plan when possible.

## Disclosure policy

We ask reporters to allow a reasonable time for a fix to be developed and
released before public disclosure. We will coordinate responsibly to avoid
exposing users to unnecessary risk.
