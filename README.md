<a id="top"></a>

# Rhythmo

<img alt="Logo" src="assets/images/app-logo.png" width="120" height="120" />

[![Open Source](https://img.shields.io/badge/Open%20Source-MIT%20Licence-green.svg)](LICENSE)

![Continuous Integration](https://github.com/ASPTechInc/Rhythmo/actions/workflows/ci.yml/badge.svg)

## Table of contents

- [Overview](#overview)
- [Objectives](#objectives)
- [Features](#features)
- [Future improvements](#future-improvements)
- [Screenshots](#screenshots)
  - [Dark mode](#dark-mode)
  - [Light mode](#light-mode)
- [Project structure](#project-structure)
- [Requirements](#requirements)
- [Development setup](#development-setup)
- [Using the website](#using-the-website)
- [Settings and updates](#settings-and-updates)
- [Backup and moving your habits](#backup-and-moving-your-habits)
- [Running the application](#running-the-application)
  - [Go CLI](#go-cli)
  - [Web application](#web-application)
  - [Docker](#docker)
  - [Published Docker image](#published-docker-image)
  - [VS Code](#vs-code)
  - [Makefile](#makefile)
- [API usage](#api-usage)
- [Testing the application](#testing-the-application)
- [Formatting project code](#formatting-project-code)
- [Releasing the application](#releasing-the-application)
- [Data and privacy](#data-and-privacy)
- [Build the project from scratch](#build-the-project-from-scratch)
- [Contributing and documentation](#contributing-and-documentation)
- [Licence](#licence)
- [Other projects](#other-projects)
- [Support](#support)

---

[Go to bottom](#bottom)

## Overview

**Try it now: [asptechinc.github.io/Rhythmo](https://asptechinc.github.io/Rhythmo/)**. There is nothing to install and it works on phones too.

Rhythmo is a free and open-source, full-stack habit tracker that helps you build and maintain good habits. It has a command-line interface (CLI) built with Go, a web application powered by Java Spring Boot and PostgreSQL and a REST API that connects the two.

The CLI manages your habits from the terminal, while the web application lets you track your progress in a browser on your computer or phone.

---

## Objectives

This project serves as a learning resource for developers looking to explore the following:

- Writing clean, idiomatic Go code
- Building a full REST API with Spring Boot
- Designing a dual-mode application (CLI and web)
- Structuring multi-language projects
- CI/CD with GitHub Actions

---

## Features

| Feature                   | Description                                                                                   | Status    |
| ------------------------- | --------------------------------------------------------------------------------------------- | --------- |
| **Manage habits**         | Add, list, edit and delete habits from the CLI or the web application                         | Available |
| **Streaks**               | Mark a habit as done and count the days, weeks or months in a row, depending on its frequency | Available |
| **Web interface**         | A page that fits computers and phones                                                         | Available |
| **Themes**                | Light, dark or the same as your device                                                        | Available |
| **Backup and move**       | [Export and import](#backup-and-moving-your-habits) habits, encrypted with a password         | Available |
| **Password lock**         | [Encrypt the habits saved by the website](#using-the-website) until you enter a password      | Available |
| **Works offline**         | After the first visit, the website opens without an internet connection                       | Available |
| **Automatic updates**     | [Optional](#settings-and-updates), off by default and can be left out when building           | Available |
| **Settings and about**    | What's new, the privacy policy and the licence can be read inside the application             | Available |
| **REST API**              | Create, read, update, complete and delete habits from other programs                          | Available |
| **Shared data**           | A self-hosted CLI and web application use the same database, so they show the same habits     | Available |
| **Website**               | [Use Rhythmo in a browser](#using-the-website) with nothing to install                        | Available |
| **Self-hosted**           | Run it yourself with your PostgreSQL database, with no analytics or adverts                   | Available |
| **Sign-in and reminders** | Reminder times can be stored but do not send notifications yet and there are no user accounts | Planned   |

---

## Future improvements

These are ideas, not promises. Contributions are welcome:

- **Translations**: show the website, web application and CLI in other languages, with files that volunteers can translate
- **Reminders**: send a notification at the time stored with a habit
- **History**: keep every completion, so that a missed day can be filled in later and show a calendar and success rate
- **Skipped days**: rest or be ill without losing a streak
- **Sign-in**: separate habits for each person, so that a self-hosted copy can be shared safely
- **Sync**: keep the website and a self-hosted copy up to date with each other
- **Packages**: install the CLI from Homebrew, Flathub or a Linux distribution

More are listed in the [API documentation](docs/md/api.md#future-improvements).

---

## Screenshots

Taken from the running project with example habits.

### Dark mode

**Website and web application**

|                                                 **Habit list**                                                 |                                                 **Mark as done**                                                 |                                                **Add a habit**                                                 |
| :------------------------------------------------------------------------------------------------------------: | :--------------------------------------------------------------------------------------------------------------: | :------------------------------------------------------------------------------------------------------------: |
| <img alt="Website and web app: habit list, dark mode" src="assets/screenshots/dark-theme/web-home-dark.png" /> | <img alt="Website and web app: mark as done, dark mode" src="assets/screenshots/dark-theme/web-done-dark.png" /> | <img alt="Website and web app: add a habit, dark mode" src="assets/screenshots/dark-theme/web-add-dark.png" /> |

|                                                 **Edit a habit**                                                 |                                                   **Without a connection**                                                  |                                                   **Settings**                                                   |
| :--------------------------------------------------------------------------------------------------------------: | :-------------------------------------------------------------------------------------------------------------------------: | :--------------------------------------------------------------------------------------------------------------: |
| <img alt="Website and web app: edit a habit, dark mode" src="assets/screenshots/dark-theme/web-edit-dark.png" /> | <img alt="Website and web app: without a connection, dark mode" src="assets/screenshots/dark-theme/web-offline-dark.png" /> | <img alt="Website and web app: settings, dark mode" src="assets/screenshots/dark-theme/web-settings-dark.png" /> |

|                                                   **Encrypt a backup**                                                   |                                                  **Backup**                                                  |                                                 **Locked website**                                                 |
| :----------------------------------------------------------------------------------------------------------------------: | :----------------------------------------------------------------------------------------------------------: | :----------------------------------------------------------------------------------------------------------------: |
| <img alt="Website and web app: encrypt a backup, dark mode" src="assets/screenshots/dark-theme/web-password-dark.png" /> | <img alt="Website and web app: backup, dark mode" src="assets/screenshots/dark-theme/web-backup-dark.png" /> | <img alt="Website and web app: locked website, dark mode" src="assets/screenshots/dark-theme/web-lock-dark.png" /> |

|                                                    **What's new**                                                   |                                                  **Update notice**                                                  |
| :-----------------------------------------------------------------------------------------------------------------: | :-----------------------------------------------------------------------------------------------------------------: |
| <img alt="Website and web app: what's new, dark mode" src="assets/screenshots/dark-theme/web-whats-new-dark.png" /> | <img alt="Website and web app: update notice, dark mode" src="assets/screenshots/dark-theme/web-update-dark.png" /> |

**Command line**

|                                               **List habits**                                                |                                               **Add a habit**                                               |                                                **Mark as done**                                               |
| :----------------------------------------------------------------------------------------------------------: | :---------------------------------------------------------------------------------------------------------: | :-----------------------------------------------------------------------------------------------------------: |
| <img alt="Command line: list habits, dark mode" src="assets/screenshots/dark-theme/list-command-dark.png" /> | <img alt="Command line: add a habit, dark mode" src="assets/screenshots/dark-theme/add-command-dark.png" /> | <img alt="Command line: mark as done, dark mode" src="assets/screenshots/dark-theme/done-command-dark.png" /> |

|                                                **Edit a habit**                                               |                                                 **Delete a habit**                                                |                                                **Check the connection**                                               |
| :-----------------------------------------------------------------------------------------------------------: | :---------------------------------------------------------------------------------------------------------------: | :-------------------------------------------------------------------------------------------------------------------: |
| <img alt="Command line: edit a habit, dark mode" src="assets/screenshots/dark-theme/edit-command-dark.png" /> | <img alt="Command line: delete a habit, dark mode" src="assets/screenshots/dark-theme/delete-command-dark.png" /> | <img alt="Command line: check the connection, dark mode" src="assets/screenshots/dark-theme/sync-command-dark.png" /> |

|                                                **Export a backup**                                                 |                                                **Import a backup**                                                 |
| :----------------------------------------------------------------------------------------------------------------: | :----------------------------------------------------------------------------------------------------------------: |
| <img alt="Command line: export a backup, dark mode" src="assets/screenshots/dark-theme/export-command-dark.png" /> | <img alt="Command line: import a backup, dark mode" src="assets/screenshots/dark-theme/import-command-dark.png" /> |

|                                                **Automatic updates**                                                 |                                                **Help**                                               |
| :------------------------------------------------------------------------------------------------------------------: | :---------------------------------------------------------------------------------------------------: |
| <img alt="Command line: automatic updates, dark mode" src="assets/screenshots/dark-theme/update-command-dark.png" /> | <img alt="Command line: help, dark mode" src="assets/screenshots/dark-theme/help-command-dark.png" /> |

**REST API**

|                                           **Get a habit**                                           |                                            **Create and complete a habit**                                             |
| :-------------------------------------------------------------------------------------------------: | :--------------------------------------------------------------------------------------------------------------------: |
| <img alt="REST API: get a habit, dark mode" src="assets/screenshots/dark-theme/web-api-dark.png" /> | <img alt="REST API: create and complete a habit, dark mode" src="assets/screenshots/dark-theme/api-create-dark.png" /> |

### Light mode

**Website and web application**

|                                                   **Habit list**                                                  |                                                   **Mark as done**                                                  |                                                  **Add a habit**                                                  |
| :---------------------------------------------------------------------------------------------------------------: | :-----------------------------------------------------------------------------------------------------------------: | :---------------------------------------------------------------------------------------------------------------: |
| <img alt="Website and web app: habit list, light mode" src="assets/screenshots/light-theme/web-home-light.png" /> | <img alt="Website and web app: mark as done, light mode" src="assets/screenshots/light-theme/web-done-light.png" /> | <img alt="Website and web app: add a habit, light mode" src="assets/screenshots/light-theme/web-add-light.png" /> |

|                                                   **Edit a habit**                                                  |                                                    **Without a connection**                                                    |                                                     **Settings**                                                    |
| :-----------------------------------------------------------------------------------------------------------------: | :----------------------------------------------------------------------------------------------------------------------------: | :-----------------------------------------------------------------------------------------------------------------: |
| <img alt="Website and web app: edit a habit, light mode" src="assets/screenshots/light-theme/web-edit-light.png" /> | <img alt="Website and web app: without a connection, light mode" src="assets/screenshots/light-theme/web-offline-light.png" /> | <img alt="Website and web app: settings, light mode" src="assets/screenshots/light-theme/web-settings-light.png" /> |

|                                                     **Encrypt a backup**                                                    |                                                    **Backup**                                                   |                                                   **Locked website**                                                  |
| :-------------------------------------------------------------------------------------------------------------------------: | :-------------------------------------------------------------------------------------------------------------: | :-------------------------------------------------------------------------------------------------------------------: |
| <img alt="Website and web app: encrypt a backup, light mode" src="assets/screenshots/light-theme/web-password-light.png" /> | <img alt="Website and web app: backup, light mode" src="assets/screenshots/light-theme/web-backup-light.png" /> | <img alt="Website and web app: locked website, light mode" src="assets/screenshots/light-theme/web-lock-light.png" /> |

|                                                     **What's new**                                                     |                                                   **Update notice**                                                    |
| :--------------------------------------------------------------------------------------------------------------------: | :--------------------------------------------------------------------------------------------------------------------: |
| <img alt="Website and web app: what's new, light mode" src="assets/screenshots/light-theme/web-whats-new-light.png" /> | <img alt="Website and web app: update notice, light mode" src="assets/screenshots/light-theme/web-update-light.png" /> |

**Command line**

|                                                 **List habits**                                                 |                                                **Add a habit**                                                 |                                                 **Mark as done**                                                 |
| :-------------------------------------------------------------------------------------------------------------: | :------------------------------------------------------------------------------------------------------------: | :--------------------------------------------------------------------------------------------------------------: |
| <img alt="Command line: list habits, light mode" src="assets/screenshots/light-theme/list-command-light.png" /> | <img alt="Command line: add a habit, light mode" src="assets/screenshots/light-theme/add-command-light.png" /> | <img alt="Command line: mark as done, light mode" src="assets/screenshots/light-theme/done-command-light.png" /> |

|                                                 **Edit a habit**                                                 |                                                  **Delete a habit**                                                  |                                                 **Check the connection**                                                 |
| :--------------------------------------------------------------------------------------------------------------: | :------------------------------------------------------------------------------------------------------------------: | :----------------------------------------------------------------------------------------------------------------------: |
| <img alt="Command line: edit a habit, light mode" src="assets/screenshots/light-theme/edit-command-light.png" /> | <img alt="Command line: delete a habit, light mode" src="assets/screenshots/light-theme/delete-command-light.png" /> | <img alt="Command line: check the connection, light mode" src="assets/screenshots/light-theme/sync-command-light.png" /> |

|                                                  **Export a backup**                                                  |                                                  **Import a backup**                                                  |
| :-------------------------------------------------------------------------------------------------------------------: | :-------------------------------------------------------------------------------------------------------------------: |
| <img alt="Command line: export a backup, light mode" src="assets/screenshots/light-theme/export-command-light.png" /> | <img alt="Command line: import a backup, light mode" src="assets/screenshots/light-theme/import-command-light.png" /> |

|                                                  **Automatic updates**                                                  |                                                 **Help**                                                 |
| :---------------------------------------------------------------------------------------------------------------------: | :------------------------------------------------------------------------------------------------------: |
| <img alt="Command line: automatic updates, light mode" src="assets/screenshots/light-theme/update-command-light.png" /> | <img alt="Command line: help, light mode" src="assets/screenshots/light-theme/help-command-light.png" /> |

**REST API**

|                                            **Get a habit**                                             |                                              **Create and complete a habit**                                              |
| :----------------------------------------------------------------------------------------------------: | :-----------------------------------------------------------------------------------------------------------------------: |
| <img alt="REST API: get a habit, light mode" src="assets/screenshots/light-theme/web-api-light.png" /> | <img alt="REST API: create and complete a habit, light mode" src="assets/screenshots/light-theme/api-create-light.png" /> |

---

## Project structure

```
cli/                  Go CLI
  api/                HTTP client for the REST API
  cmd/                Cobra commands (add, delete, done, edit, export, import, list, sync, update)
  config/             Environment variables and version
  db/                 PostgreSQL queries
  model/              Habit type, streak rules and backup format
  update/             Optional updates from GitHub releases
web/                  Spring Boot web application and REST API
  src/main/java/      Controllers, service, repository and Habit entity
  src/main/resources/ Settings, web page, styles and scripts
  pages/              Browser storage, offline support and tests for the public website
  src/test/           Tests (use an in-memory H2 database)
scripts/              Database setup, licence audit and helper scripts
docs/                 Guides, as Markdown (md/) and HTML (html/)
assets/               Logo and screenshots
.github/              Issue and pull request templates, workflows, Dependabot
.husky/               Git hooks
docker-compose.yaml   PostgreSQL, web application and CLI containers, built from source
docker-compose.release.yaml  PostgreSQL and the published web application image
```

See [architecture.md](docs/md/architecture.md) for more detail.

---

## Requirements

- **Go**: 1.26 or newer
- **Java**: JDK 17 or newer
- **PostgreSQL** or **Docker** to run it in a container. The [Docker](#docker) commands also need the Compose plugin
- **Node.js and npm** (optional): only for the Git hooks used when contributing

Maven does not need to be installed: the project includes the Maven wrapper (`mvnw`).

---

## Development setup

### 1. Clone the repository

```bash
git clone https://github.com/ASPTechInc/Rhythmo.git
cd Rhythmo
```

### 2. Create the settings files

```bash
cp .env.example .env
```

The values in it work with the Docker database below. If you use your PostgreSQL server, change them to match it. The CLI finds `.env` in the project root or in `cli/`.

### 3. Set up the database

With Docker, this starts PostgreSQL on port 5433 and creates the tables and sample habits the first time. The port differs from PostgreSQL's usual 5432 so that it does not clash with another server:

```bash
./scripts/start-db.sh
```

Without Docker, create a PostgreSQL database and load the script yourself:

```bash
createdb rhythmo_db
psql -d rhythmo_db -f scripts/init.sql
psql -d rhythmo_db -f scripts/sample-data.sql  # Optional sample habits
```

The web application's connection settings are in [application.properties](web/src/main/resources/application.properties). It reads the same `DB_*` names from environment variables and its default values match the Docker database.

### 4. Install the Git hooks (optional)

```bash
npm install
```

---

## Using the website

Open [asptechinc.github.io/Rhythmo](https://asptechinc.github.io/Rhythmo/) in a browser on your computer or phone. On a phone, choose **Add to Home screen** or **Install** in the browser menu to open it like an application.

The website keeps your habits in that browser only. They are not sent anywhere, do not appear on your other devices and are deleted if you clear the site's data, so [export a backup](#backup-and-moving-your-habits) now and then. To use the CLI, the REST API or one shared list, run Rhythmo yourself as described below.

To keep them private from other people who use the browser, choose **Settings**, then **Set a password** under **Lock**. The saved habits are then encrypted and the website locks when you close or reload it or after 15 minutes without use. **A forgotten password cannot be recovered**, so export a backup too. The lock is only on the website: a self-hosted copy keeps habits in your database.

---

## Settings and updates

Choose **Settings** at the top of the website or web application to:

- Use the **system**, **light** or **dark** theme.
- Turn on automatic updates or check for updates.
- [Export or import a backup](#backup-and-moving-your-habits).
- Read what's new, the privacy policy and the licence. They are part of the application, so they do not open another website. Only **Source code** and **Report a problem** do.

Updates are never installed unless you ask for them:

| Where               | With automatic updates on                                                                | By hand                                           |
| ------------------- | ---------------------------------------------------------------------------------------- | ------------------------------------------------- |
| **Website**         | Installs new versions when it finds them                                                 | **Check for updates**, then **Update**            |
| **CLI**             | Checks GitHub once a day after a command and installs new versions                      | `rhythmo-cli update`                              |
| **Self-hosted application** | Checks GitHub once a day and shows a notice. It cannot install them, as it has no sign-in | [Get the new release](#published-docker-image)    |

To turn automatic updates on in a downloaded copy of the CLI, run `rhythmo-cli update --auto on`. A copy built from source is updated with `git pull`.

Application stores and Linux distributions usually do not allow applications to update themselves. To build Rhythmo without any of this, set `NO_UPDATES=1`:

```bash
make web build-cli pages NO_UPDATES=1
```

---

## Backup and moving your habits

Your habits are yours, so you can take them with you at any time. Choose **Settings**, then **Export** under **Backup**, on the website or web application or use the CLI:

```bash
cd cli
go run . export habits.json
go run . import habits.json
```

Backups are encrypted with a password that you choose. **Keep the password safe**: without it, nobody can open the file, including the developer. To save a file that other programs can read, choose **Export without a password** or add `--plain` in the CLI.

The same file works in all of them, for example to move from the website to your server. Importing skips habits you already have and never overwrites anything. The [backup format](docs/md/backup-format.md) is documented, so other programs can use it too.

---

## Running the application

### Go CLI

```bash
cd cli
go run . list
go run . add "Read a book" --frequency weekly --category learning
go run . done 1
go run . edit 1 --name "Read two chapters"
go run . delete 1
```

The CLI uses the web application at `API_URL`, so start the web application first. To use the database directly instead, leave `API_URL` empty in `.env`. See the [CLI documentation](docs/md/cli.md) for all options.

### Web application

```bash
cd web
./mvnw spring-boot:run
```

The application runs at `http://localhost:8080`. Only your computer can open it. To use your copy on a phone:

1. Connect the phone and the computer to the same Wi-Fi network. Only do this on a network you trust, because there is no sign-in: anyone on it can see and change your habits.
2. Start the web application so that other devices can reach it:

   ```bash
   cd web
   SERVER_ADDRESS=0.0.0.0 ./mvnw spring-boot:run
   ```

3. Find the computer's IP address with `hostname -I`, then open `http://<ip-address>:8080` in the phone's browser.

If you open it with a domain name instead, such as `habits.example.com`, set `ALLOWED_HOSTS=habits.example.com` too. Names that could belong to another website are refused, to keep your habits private.

If the page does not load, check that a firewall or VPN on either device is not blocking local connections.

### Docker

```bash
# Start PostgreSQL and the web application
docker compose up --build

# Run a CLI command
docker compose run --rm cli list

# Stop everything
docker compose down
```

### Published Docker image

This runs a release without the source code. You need Docker with the Compose plugin.

1. Download `docker-compose.release.yaml` and `init.sql` from the [latest release](https://github.com/ASPTechInc/Rhythmo/releases/latest) into an empty folder.
2. In the same folder, create a file called `.env` with a password of letters and numbers and your time zone:

   ```bash
   DB_PASSWORD=ChooseALongPassword123
   TZ=Europe/London
   ```

3. Start Rhythmo, then open `http://localhost:8080`:

   ```bash
   docker compose -f docker-compose.release.yaml up -d
   ```

To update, run the same command with `pull` instead of `up -d`, then start it again. To keep one version, add `RHYTHMO_VERSION=1.0.0` to `.env`. The image is [ghcr.io/asptechinc/rhythmo](https://github.com/ASPTechInc/Rhythmo/pkgs/container/rhythmo), for Intel/AMD and ARM computers.

### VS Code

1. Open the command palette with `Ctrl` + `Shift` + `P` and choose **Debug: Select and Start Debugging** or click the dropdown next to the green Run button.
2. Pick a configuration. Each one starts PostgreSQL with Docker first:
   - **Rhythmo web application** opens `http://localhost:8080` in your browser when it is ready.
   - **Rhythmo web application (open to phones on my Wi-Fi)** also lets [your phone](#web-application) connect.
   - **Rhythmo CLI** asks which command to run, such as `list` or `add "Read a book"`.
3. To stop the web application, click the red square stop button in the debug panel.

The [Java](https://marketplace.visualstudio.com/items?itemName=vscjava.vscode-java-pack) and [Go](https://marketplace.visualstudio.com/items?itemName=golang.go) extensions are needed. If VS Code offers to install `dlv`, accept it: it is the Go debugger.

### Makefile

```bash
make run-web      # Build and run the web application
make db           # Start PostgreSQL with Docker
make cli ARGS=list  # Run a CLI command
make build-cli    # Build the Go CLI binary
make screenshots  # Retake the screenshots above
make pages        # Build the public website in dist/pages
make docker-up    # Start everything with Docker
make docker-down  # Stop Docker services
make vulnerabilities  # Look for known vulnerabilities in the CLI
make help         # List every command
```

---

## API usage

```bash
curl http://localhost:8080/api/habits
curl http://localhost:8080/api/habits/category/Health
curl -X POST http://localhost:8080/api/habits -H "Content-Type: application/json" -d '{"name": "Exercise", "frequency": "weekly"}'
curl -X PUT http://localhost:8080/api/habits/1/done
```

The REST Client extension can be used to test the API endpoints directly from VS Code. See the [API documentation](docs/md/api.md) for every endpoint.

---

## Testing the application

```bash
# Everything CI checks for the CLI and web application
make verify

# Go CLI only
cd cli && go test ./...

# Web application only
cd web && ./mvnw verify
```

These tests do not need PostgreSQL. Two more sets need extra software and CI runs them too:

| Command             | What it tests                                                                                                           | Needs              |
| ------------------- | ----------------------------------------------------------------------------------------------------------------------- | ------------------ |
| `make test-db`      | The CLI and web application with the real tables, in a temporary PostgreSQL database                                            | Docker             |
| `make test-browser` | The website and the web application's page: habits, backup, lock, themes, updates, offline use and that it contacts no other website | Chrome or Chromium |
| `make test-all`     | Everything                                                                                                              | Both               |

---

## Formatting project code

```bash
# Format Go code
cd cli && gofmt -w .

# Check Go formatting and run static analysis
make lint

# Check licences
make audit
reuse lint
```

---

## Releasing the application

Pushing a tag that matches `v*` and points to a commit on `main` runs the tests and creates a GitHub release. It contains CLI binaries for Linux, macOS and Windows, the web application as a `.jar` file, the files for [running the Docker image](#published-docker-image) and SHA-256 checksums. `THIRD_PARTY_NOTICES.txt` has the licences of the libraries inside them. It also publishes the image to GitHub Container Registry.

```bash
git tag v1.0.0
git push origin v1.0.0
```

To check that a downloaded file was built from this repository, run `gh attestation verify <file> --repo ASPTechInc/Rhythmo`.

See [Releasing the application](docs/md/DEVELOPER_NOTES.md#releasing-the-application) in the developer notes.

---

## Data and privacy

- You can [export all your habits](#backup-and-moving-your-habits) at any time.
- The website stores habits in your browser only.
- When you run Rhythmo yourself, habits are stored in the PostgreSQL database you configure. Nothing is sent to the developer.
- Checking for updates is optional and asks GitHub for the newest version. It does not send your habits.
- Rhythmo has no analytics, advertising or crash reporting.
- The web application has no sign-in yet, so do not expose it to the internet.

See [PRIVACY_POLICY.md](PRIVACY_POLICY.md) for details.

---

## Build the project from scratch

Check out the guides:

- [Set up a Go CLI project](docs/md/go-setup.md)
- [Create a Java Spring Boot REST API](docs/md/java-setup.md)
- [Set up Docker for Ubuntu-based systems](docs/md/docker-setup.md)
- [Full-stack walkthrough](docs/md/full-stack-walkthrough.md)

---

## Contributing and documentation

Contributions are welcome! If you find any issues or have suggestions, feel free to open an issue.

- [CONTRIBUTING.md](CONTRIBUTING.md): how to set up, check and submit changes
- [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md): expected behaviour in the community
- [docs/md/DEVELOPER_NOTES.md](docs/md/DEVELOPER_NOTES.md): Git hooks, dependency upgrades, releases and workflow testing
- [CHANGELOG.md](CHANGELOG.md), [SECURITY.md](SECURITY.md) and [PRIVACY_POLICY.md](PRIVACY_POLICY.md)

---

## Licence

Rhythmo is open source under the [MIT Licence](LICENSE). You can use, modify and distribute this project as long as you include the original licence.

Every library shipped with Rhythmo also has a free and open-source licence, which `make audit` and CI check. The project follows the [REUSE specification](https://reuse.software). A few third-party files have separate licences, which are listed in [REUSE.toml](REUSE.toml).

---

## Other projects

View [other projects by ASPTechnologies Incorporation](docs/md/FOSS_PROJECTS.md).

---

## Support

![developer](https://img.shields.io/badge/Developed%20By%20%3A-ASPTechnologies%20Incorporation-blue) | [!["Buy Me A Coffee"](https://www.buymeacoffee.com/assets/img/custom_images/orange_img.png)](https://buymeacoffee.com/asptechinc)

Developed by [**ASPTechnologies Incorporation**](https://github.com/ASPTechInc 'GitHub ASPTechInc').




[Back to top](#top)

<a id="bottom"></a>
