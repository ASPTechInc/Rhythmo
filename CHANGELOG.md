# Changelog

Notable changes to [Rhythmo](https://github.com/ASPTechInc/Rhythmo) are recorded here.

# [v1.0.0](https://github.com/ASPTechInc/Rhythmo/tree/v1.0.0) (2026-12-31)

Rhythmo is a habit tracker with a Go command-line interface and a Spring Boot web application backed by PostgreSQL.

### Added

- **CLI** - `list`, `add`, `edit`, `done` and `delete` manage habits and `sync` checks the connection. They use the web application or the database directly.
- **Web interface** - A page for adding, editing, completing and deleting habits on a computer or phone.
- **Website** - A version at https://asptechinc.github.io/Rhythmo/ that keeps habits in the browser, with nothing to install.
- **Backup** - Export and import habits in a documented format, encrypted with a password if you want, on the website and web application and in the CLI and REST API.
- **Themes** - Use the system, light or dark theme.
- **Settings** - A settings window with the theme, updates, backup, what's new, privacy policy, licence and links to the source code and issue tracker.
- **Automatic updates** - Optional on the website and in the CLI. A self-hosted web application can show when there is a new version. Building with `NO_UPDATES=1` leaves this out.
- **Password lock** - The website can encrypt the habits saved in the browser and ask for a password to open them.
- **Offline use** - The website opens without an internet connection after the first visit.
- **REST API** - Create, read, update, complete and delete habits at `/api/habits`.
- **Streaks** - Count consecutive days, weeks or months, depending on the habit's frequency.
- **Database** - PostgreSQL setup script with sample categories and habits.
- **Docker** - Containers for PostgreSQL, the web application and the CLI.
- **Published image** - Releases include a Docker image at `ghcr.io/asptechinc/rhythmo` and `docker-compose.release.yaml` to run it.
- **Git hooks** - Checks before each commit and push, using husky.
- **Protection from other websites** - The web application refuses unknown domain names and the page only runs its scripts.
- **Tests** - The CLI, web application and website are tested, including with PostgreSQL and in a browser.
- **Release files** - Releases include third-party licences and a record of how the files were built.
- **Workflows** - Continuous integration, licence audit and GitHub releases.

### Changed

- Upgraded to Spring Boot 4.2, PostgreSQL 19 and the latest Go modules.
- The development database uses port 5433, so that it does not clash with another PostgreSQL server.
- The web application only accepts connections from the computer it runs on unless `SERVER_ADDRESS` is set.
- Added the Maven wrapper, so Maven no longer needs to be installed.

### Fixed

- The Maven build now compiles the Java code. It previously looked for the source files in the wrong folder and built an empty application.
- `scripts/init.sql` no longer stops with a syntax error.
- The web application now uses the tables that `scripts/init.sql` creates. Every habit request failed before.
- The CLI no longer connects to the database and prints "Hello, world!" after each command.
