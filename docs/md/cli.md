# Rhythmo — Build better habits with rhythm

**File:** [cli.md](https://github.com/ASPTechInc/Rhythmo/blob/main/docs/md/cli.md)

Repo: [https://github.com/ASPTechInc/Rhythmo](https://github.com/ASPTechInc/Rhythmo)

---

# Rhythmo CLI documentation

This is the command-line interface (CLI) tool written in Go to manage your daily habits from the terminal.

## How to Run

```bash
./scripts/start-db.sh   # Starts PostgreSQL with Docker
cd cli
go run . list
```

## How to Build

```bash
go build -o rhythmo-cli .
./rhythmo-cli list
```

## Commands

| Command           | Description                                     | Example                       |
| ----------------- | ----------------------------------------------- | ----------------------------- |
| `list`            | View all habits and their streaks               | `rhythmo-cli list`            |
| `add "Read Book"` | Add a new habit                                 | `rhythmo-cli add "Read Book"` |
| `done 3`          | Mark habit ID 3 as completed today              | `rhythmo-cli done 3`          |
| `edit 3`          | Change habit ID 3                               | `rhythmo-cli edit 3 --name "Read"` |
| `delete 5`        | Delete habit with ID 5                          | `rhythmo-cli delete 5`        |
| `export [file]`   | Save all habits to an encrypted [backup file](backup-format.md) | `rhythmo-cli export habits.json` |
| `import <file>`   | Add the habits from a backup file               | `rhythmo-cli import habits.json` |
| `sync`            | Check the connection to the web application or database | `rhythmo-cli sync`            |
| `update`          | Install the newest version                      | `rhythmo-cli update`          |

`add` accepts `--frequency`, `--category`, `--priority`, `--description`, `--reminder`, `--status`, `--start-date` and `--end-date`. `edit` accepts the same options, plus `--name` and without `--start-date` and changes only the ones you give. `done` accepts `--date`. Dates are written as DD-MM-YYYY. Add `--help` to any command to see its options.

`export` asks for a password of at least 8 characters and `import` asks for it again. Use `export --plain` for a file without encryption. In a script, set `RHYTHMO_BACKUP_PASSWORD` instead of typing the password.

A failed command prints the reason and exits with status 1.

## Updates

`update` downloads the newest release from GitHub, checks it against the release's SHA-256 checksums and replaces the program.

```bash
rhythmo-cli update --check     # Only say whether there is a new version
rhythmo-cli update --auto on   # Check once a day, after a command and install new versions
rhythmo-cli update --auto off
```

Automatic updates are off by default. A copy built from source does not update itself: use `git pull`. The Docker image has no `update` command and neither does a program built with `go build -tags noupdate`.

## Web application or database

The CLI keeps no copy of your habits. It reads its settings from `.env` in the project root or in `cli/`:

- With `API_URL` set, it uses the web application's REST API, so the web application must be running. `--api` overrides the address for one command.
- With `API_URL` empty, it uses the database set by the `DB_*` values.

See [API documentation](api.md) for details of the REST API.

## Running Tests

```bash
cd cli
go test ./...
```
