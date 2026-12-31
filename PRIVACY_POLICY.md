# Privacy policy

Last updated: 31-12-2026

Rhythmo is a free and open source software (FOSS) habit tracker with a command-line interface (CLI),
a web application and a REST API. You can run it yourself or use the public website. This privacy policy explains what data it
handles and how.

## Summary

- The public website stores your habits only in your browser.
- When you run Rhythmo yourself, it stores data only in the PostgreSQL database you configure.
- Rhythmo does not send your data to the developer or to any third party.
- Rhythmo does not contain analytics, advertising or crash-reporting trackers.
- There is no online account.

## The public website

The website at https://asptechinc.github.io/Rhythmo/ keeps your habits in your browser's storage. They
are never sent to the developer, GitHub or anyone else. A copy of the page itself is also kept, so
that it opens without a connection and so are your theme and update choices. Clearing the site's data
in your browser deletes them.

Browsers treat every page at `asptechinc.github.io` as one website, so other projects that the developer
publishes there could technically read this storage. Rhythmo's own pages load nothing from elsewhere.

You can set a password in the settings. Your habits are then encrypted in the browser's storage and can
only be read after the password is entered. The password is never stored or sent, so it cannot be
recovered. The lock protects saved habits, not a page that is already open and unlocked.

Your browser asks this website whether the page has changed when you open it. With automatic updates
turned on, it also asks every hour while the page stays open.

GitHub hosts the website and logs visitors' IP addresses for security. See the
[GitHub privacy statement](https://docs.github.com/site-policy/privacy-policies/github-general-privacy-statement).

The rest of this policy is about running Rhythmo yourself.

## Data we process

The database can hold:

- **Habits**: name, description, category, status, priority, frequency, reminder, streak and start,
  end and last completed dates.
- **Users**: username, email address and password hash. The database has a table for these, but the
  CLI and web application do not offer sign-up or sign-in yet.

Habits can reveal personal details, such as information about your health, so protect the database
as you would any other private data.

## Network connections

- The CLI connects to the web application at the address in `API_URL` or directly to your database when
  `API_URL` is empty.
- The web application connects to your database.
- Neither connects to any other service, unless you check for updates.

Checking for updates is off until you choose it. The CLI and web application then ask GitHub for the newest
version, once a day if you turn on automatic updates. The CLI also downloads new versions from GitHub.
GitHub sees the IP address of the computer that asks, but no habits or other details are sent. Some
copies of Rhythmo, such as those from application stores, may be built without this feature.

If you run the web application or database on another computer, the owner of that computer may be able to
see your data. The web application only accepts connections from the computer it runs on unless you set
`SERVER_ADDRESS`. It has no sign-in yet, so anyone who can reach it can read and change your habits.

## Files on your computer

- `.env` holds your database details, including the password. Git ignores this file.
- `rhythmo/updates.json` in your user configuration folder, such as `~/.config`, records whether the CLI
  updates automatically and when it last checked. It is only created if you change that setting.

## Taking your data with you

You can export all your habits to a file from the website, the web application or the CLI. The file is encrypted
with a password that you choose, unless you export it without one. Encryption happens in your browser or
in the CLI and the password is never stored or sent. Nobody can open the file if you forget it.

## Data retention and deletion

Data stays in your database until you delete it. You can delete habits in the web application or
with the CLI's `delete` command. To delete the whole database, use the command for the way you
started it:

```bash
# Started with scripts/start-db.sh, make db or VS Code
docker rm -f rhythmo_dev_db && docker volume rm rhythmo_dev_db

# Started with Docker Compose
docker compose down --volumes

# Started from the published image
docker compose -f docker-compose.release.yaml down --volumes
```

## Children

Rhythmo is a general-purpose tool. The developer does not collect personal information from anyone,
including children.

## Open source transparency

You can inspect the source code to verify how data is handled because Rhythmo is FOSS:

- Repository: https://github.com/ASPTechInc/Rhythmo

## Changes to this policy

This policy may be updated over time to reflect changes to Rhythmo. The latest version is always kept
in the official repository.

## Contact

For privacy questions or concerns, open an issue at
https://github.com/ASPTechInc/Rhythmo/issues (please do not include your personal data in it).
