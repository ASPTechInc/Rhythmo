# Developer notes

## Table of contents

- [Overview](#overview)
- [FOSS and privacy principles](#foss-and-privacy-principles)
- [Architecture](#architecture)
- [Useful commands for developers](#useful-commands-for-developers)
- [Git hooks](#git-hooks)
- [Using a different GitHub account from VS Code](#using-a-different-github-account-from-vs-code)
- [Upgrading dependencies](#upgrading-dependencies)
- [Updating version notes](#updating-version-notes)
- [Releasing the application](#releasing-the-application)
- [Building without updates](#building-without-updates)
- [Publishing the website](#publishing-the-website)
- [Updating the screenshots](#updating-the-screenshots)
- [Updating the HTML documentation](#updating-the-html-documentation)
- [Testing GitHub workflows locally](#testing-github-workflows-locally)
- [Stop tracking files in Git](#stop-tracking-files-in-git)
- [Convert MP4 to GIF](#convert-mp4-to-gif)

---

## Overview

This document covers the day-to-day tasks needed to work on and release Rhythmo. It complements the
[README](/README.md) and [CONTRIBUTING](/CONTRIBUTING.md).

---

## FOSS and privacy principles

Keep these properties when changing Rhythmo:

- **No tracking** Do not add analytics, crash reporting or adverts.
- **No proprietary code** Every dependency that is shipped must have a free and open-source licence.
  `make audit` checks this and so does CI.
- **User-controlled data** Habits stay in the database the user configures.
- **Open data** Everything a user enters must be included in the [backup format](backup-format.md).
  When you add a field to habits, add it there and to the import code in Java, Go and JavaScript.
- **Private backups** Encryption happens in the browser or CLI. Never send a backup's password to the
  server. `cli/model/testdata` has a file from each, which both must still open after a change.
- **No other websites** The web page must not load anything from elsewhere and only **Source code** and
  **Report a problem** link to another website. `make test-browser` checks
  this.
- **Clear licensing** The repository follows the [REUSE specification](https://reuse.software). Run
  `reuse lint` after adding files that come from elsewhere and record their licence in
  [REUSE.toml](/REUSE.toml).

---

## Architecture

| Part                                          | Responsibility                                              |
| --------------------------------------------- | ----------------------------------------------------------- |
| `cli/cmd/`                                    | Cobra commands                                              |
| `cli/api/`                                    | Calls the REST API at `API_URL`                             |
| `cli/db/`                                     | Reads and writes PostgreSQL directly                        |
| `web/src/main/java/com/rhythmo/app/controller/` | Pages, REST endpoints and error pages                     |
| `web/src/main/java/com/rhythmo/app/service/`  | Habit logic                                                 |
| `web/src/main/java/com/rhythmo/app/repository/` | Spring Data JPA queries                                   |
| `web/src/main/resources/`                     | Web page, styles, scripts and settings                      |
| `scripts/init.sql`                            | Creates the tables, priorities and categories               |
| `scripts/sample-data.sql`                     | Sample user and habits for development                      |

See [architecture.md](architecture.md) for the folder layout.

The streak rules are in `web/.../model/Streaks.java`, `cli/model/streak.go` and
`web/pages/local-store.js`, because the CLI and the public website work without the web application. Change all
three and their tests together.

`make db` and VS Code use the container and volume called `rhythmo_dev_db`. Docker Compose has a separate
database, so the two do not share habits. Both use port 5433, so run one at a time.

The web application has a Maven build and a Gradle build. **Maven is the main one**: the Makefile, Docker, CI
and releases use it. When you change a dependency in `web/pom.xml`, make the same change in
`web/build.gradle`.

---

## Useful commands for developers

| Command                         | What it does                                            |
| ------------------------------- | ------------------------------------------------------- |
| `make verify`                   | Go formatting and vet checks, then Go and Java tests    |
| `make lint`                     | Go formatting and vet checks only                       |
| `make test-cli`                 | Go tests only                                           |
| `make test-web`                 | Java build and tests only                               |
| `make test-browser`             | Website tests in Chrome or Chromium                     |
| `make test-db`                  | CLI and web application tests on a temporary PostgreSQL |
| `make test-all`                 | `verify` and the two above                              |
| `make notices`                  | Collect third-party licences for a release              |
| `make audit`                    | Licence check for shipped dependencies                  |
| `make vulnerabilities`          | Look for known vulnerabilities in the CLI and Go        |
| `make db`                       | Start only the database                                 |
| `docker compose down --volumes` | Stop Compose and **delete its database**                |
| `reuse lint`                    | Check that every file has licence information           |

### Memory use

These limits stop Java tools from taking most of the computer's memory. Raise the `-Xmx` value if one of
them reports `OutOfMemoryError`:

| File                    | Limits                                              |
| ----------------------- | --------------------------------------------------- |
| `.vscode/settings.json` | VS Code's Java extension, with `java.jdt.ls.vmargs` |
| `.vscode/launch.json`   | The web application when started from VS Code       |
| `web/gradle.properties` | Gradle, which also stops after 10 idle minutes      |
| `web/.mvn/jvm.config`   | Maven                                               |

---

## Git hooks

`npm install` sets up [husky](https://typicode.github.io/husky/).

- `.husky/pre-commit` checks staged files for whitespace errors, then checks the Go code or compiles
  the Java code if either has changed.
- `.husky/pre-push` runs `make verify`.

In an emergency, skip them with `git commit --no-verify` or `git push --no-verify`. CI still runs
every check.

---

## Using a different GitHub account from VS Code

The GitHub CLI (`gh`) and VS Code store their logins separately, so `gh` and Git can use one account while VS Code
stays signed in to another.

1. In your browser, sign in to GitHub as the account that has access to this repository. Then log in with `gh` and make
   Git use that login:

   ```bash
   gh auth login --hostname github.com --git-protocol https --web
   gh auth setup-git
   ```

2. Check the account. The remote should start with `https://github.com/`; with `git@github.com:`, your SSH key decides
   the account instead.

   ```bash
   gh auth status
   git remote -v
   ```

3. Set the commit author for this repository only, because logging in does not change it:

   ```bash
   git config user.name "Your Name"
   git config user.email "you@example.com"
   ```

If Git still uses the wrong account:

- **VS Code supplies a separate login:** add these to your VS Code _user_ settings (not `.vscode/`) and open a new
  terminal. Extensions stay signed in.

  ```json
  "github.gitAuthentication": false,
  "git.terminalAuthentication": false
  ```

- **A token overrides `gh`:** if `gh auth status` mentions `GH_TOKEN` or `GITHUB_TOKEN`, run
  `unset GH_TOKEN GITHUB_TOKEN` and remove it from your shell's startup file.
- **`gh` has several accounts:** choose one with `gh auth switch --user USERNAME`.

---

## Upgrading dependencies

Dependabot opens pull requests for new versions each week. To upgrade by hand:

### Go CLI

```bash
cd cli
go get -u ./...
go get toolchain@patch  # Security fixes for Go itself
go mod tidy
```

Releases are built with the `toolchain` version in `cli/go.mod`. Dependabot does not update it, but the
weekly audit workflow fails when it has a known vulnerability.

### Web application

Change the `spring-boot-starter-parent` version in `web/pom.xml` and the `org.springframework.boot`
version in `web/build.gradle`. Spring Boot chooses compatible versions of its dependencies, so do
not set those yourself. Read the Spring Boot release notes before moving to a new major version.

```bash
cd web

# Upgrade the build tools
./mvnw wrapper:wrapper -Dmaven=<version>
./gradlew wrapper --gradle-version <version>
```

### PostgreSQL

A new major version of PostgreSQL cannot read data files from an older one. Back up the database with
`pg_dump` before changing the image version in `docker-compose.yaml`, then restore it into a new
volume.

Run `make verify` and `make audit` after any upgrade.

---

## Updating version notes

1. In [CHANGELOG.md](/CHANGELOG.md), add the new version above the last one, with a heading in this form:

   ```markdown
   # [v1.1.0](https://github.com/ASPTechInc/Rhythmo/tree/v1.1.0) (2027-01-31)
   ```

2. Commit it before pushing the tag. Releases take their version number from the tag, so there is no
   other number to change.

The application shows this file under **Settings > What's new**, using `static/markdown.js`. Keep to headings,
paragraphs, lists, bold, code and links, because it does not understand tables or images.
`PRIVACY_POLICY.md` is shown in the same way.

---

## Releasing the application

The [release.yml](/.github/workflows/release.yml) workflow tests and builds the CLI and web application, then
attaches them to a GitHub release. It also publishes the web application's image to GitHub Container Registry
as `ghcr.io/asptechinc/rhythmo`. It needs no secrets.

Use three-part version numbers, such as `v1.0.0`. The image gets the tags `1.0.0`, `1.0` and `latest`.
Pre-releases such as `v1.1.0-beta.1` do not change `latest`.

**After the first release:** GitHub makes new images private. On the organisation's **Packages** page,
open **rhythmo > Package settings > Change visibility** and choose **Public** or nobody else can
download it.

Push a tag that points to a commit on `main`:

```bash
git checkout main
git tag v1.0.0
git push origin v1.0.0
```

### Rebuild an existing tag

> Replace v1.0.0 with the actual tag. Push all commits to GitHub first.

Delete the tag on GitHub and push it again, so that GitHub sees a new tag:

```bash
git push origin :refs/tags/v1.0.0
git tag -f v1.0.0
git push origin v1.0.0
```

Do not do this once people have downloaded the release. Publish a new version instead.

---

## Building without updates

Application stores and Linux distributions, such as F-Droid and Debian, install updates themselves and usually
do not accept applications that do it by themselves. `NO_UPDATES=1` leaves the whole feature out of the program,
rather than hiding it:

```bash
make web build-cli pages NO_UPDATES=1
```

| Part            | Without `make`                          | What is left out                                |
| --------------- | --------------------------------------- | ----------------------------------------------- |
| CLI             | `go build -tags noupdate`               | `cli/update/` and `cli/cmd/update.go`           |
| Web application | `./mvnw package -DnoUpdates`            | `UpdateController.java` and `static/updates.js` |
| With Gradle     | `./gradlew build -PnoUpdates`           | The same                                        |
| Website         | `NO_UPDATES=1 ./scripts/build-pages.sh` | `updates.js`                                    |

Go files for this feature start with `//go:build !noupdate`. CI tests both kinds of build.

---

## Publishing the website

GitHub Pages only serves files, so it cannot run Spring Boot or PostgreSQL. `scripts/build-pages.sh`
copies the web application's page and adds `web/pages/local-store.js`, which keeps habits in the browser and `web/pages/lock.js`, which can
protect them with a password. The
[pages.yml](/.github/workflows/pages.yml) workflow publishes the result at
https://asptechinc.github.io/Rhythmo/ when those files change on `main`.

**Set up once:** in the repository's **Settings > Pages**, set **Source** to **GitHub Actions**.

To try the website locally at `http://localhost:8000`:

```bash
make pages
python3 -m http.server 8000 --bind 127.0.0.1 --directory dist/pages
```

### Using your domain

Browsers keep storage separate for each domain, but every project at `asptechinc.github.io` shares one. A
separate domain keeps Rhythmo's habits away from the other projects. For `rhythmo.example.com`:

1. In **Settings > Pages** of this repository, set **Custom domain** to `rhythmo.example.com`.
2. Where the domain is registered, add a `CNAME` record for `rhythmo` that points to `asptechinc.github.io`.
3. When GitHub has checked it, turn on **Enforce HTTPS**. Offline use and encryption need it.
4. Replace the old address in `README.md`, `CHANGELOG.md`, `PRIVACY_POLICY.md`, `SECURITY.md`, this file and
   `pages.yml`.

The website itself needs no changes, because its links are relative. Habits do not move to the new address by
themselves: visitors must export a backup first and import it there.

---

## Updating the screenshots

Retake them when the web page or the CLI's output changes:

```bash
make screenshots
```

This runs the website, REST API and CLI with example habits in a temporary database and replaces every
image in `assets/screenshots`. It needs Docker, `jq`, Node.js 22 and Chrome or Chromium and port 8080 must
be free. The commands and example habits are in `scripts/screenshots.mjs`. If you add an image, add it to
the README too.

---

## Updating the HTML documentation

The files in `docs/html/` are generated from `docs/md/` with [pandoc](https://pandoc.org/). Run this
after changing the guides:

```bash
sudo apt install pandoc
./scripts/md-to-html.sh docs/md docs/html
```

---

## Testing GitHub workflows locally

[**`act`**](https://github.com/nektos/act) runs your `.github/workflows/` files locally inside
Docker containers, without pushing to GitHub or using Actions minutes.

### Installation

- **macOS (Homebrew)**
  ```bash
  brew install act
  ```
- **Linux**
  ```bash
  curl -s https://raw.githubusercontent.com/nektos/act/master/install.sh | sudo bash
  ```
- **Windows (Chocolatey / Scoop)**
  ```bash
  choco install act
  # or
  scoop install act
  ```

`act` needs Docker. See [docker-setup.md](docker-setup.md), including how to run it without `sudo`.

### Common commands

```bash
# List all jobs
act -l

# Run one CI job as for a pull request
act pull_request -j cli -W .github/workflows/ci.yml
act pull_request -j web -W .github/workflows/ci.yml

# Dry run of the release workflow (shows steps without executing them)
act push -n -W .github/workflows/release.yml
```

If a job needs a GitHub token, put `GITHUB_TOKEN=<github-personal-access-token>` in a file called
`.secrets` in the project root and add `--secret-file .secrets`. Git ignores this file.

---

## Stop tracking files in Git

The command `git rm -r --cached <name-of-file-or-directory>` removes a file or folder from Git without
deleting it from your computer. Run it in the project root.

```bash
# e.g. stop tracking build output that was committed by mistake
git rm -r --cached web/target/
git commit -m "Stop tracking web/target/"
```

---

## Convert MP4 to GIF

Useful for showing the CLI in the README.

### Install ffmpeg and gifsicle

- Linux (Ubuntu/Debian): `sudo apt update && sudo apt install ffmpeg gifsicle`
- macOS: `brew install ffmpeg gifsicle`
- Windows: install with `winget install ffmpeg` or download from [ffmpeg.org](https://ffmpeg.org/)

```bash
ffmpeg -i input.mp4 -vf "fps=15,scale=720:-1:flags=lanczos,split[s0][s1];[s0]palettegen[p];[s1][p]paletteuse" output.gif

# Lossy compression
gifsicle -O3 --lossy=80 output.gif -o optimised.gif
```

### Insert the GIF in README.md

```html
<p align="center">
  <img src="optimised.gif" width="600" alt="Rhythmo demo" />
</p>
```
