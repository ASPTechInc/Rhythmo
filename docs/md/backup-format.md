# Backup format

Rhythmo exports habits as a JSON file, so that you can move them between the website, the web application and
the CLI or use them in other programs. No account is needed to read it. The file is
[encrypted](#encryption) unless you export it without a password. Inside, it looks like this:

```json
{
  "app": "rhythmo",
  "version": 1,
  "exportedAt": "2026-12-31T10:00:00Z",
  "habits": [
    {
      "name": "Read a book",
      "description": "Two chapters",
      "category": "Learning",
      "priority": "High",
      "status": "active",
      "frequency": "weekly",
      "reminder": "20:00:00",
      "startDate": "2026-09-20",
      "endDate": null,
      "lastDone": "2026-12-30",
      "streak": 3
    }
  ]
}
```

- `version` and `habits` are required. `version` changes only if older versions of Rhythmo could not read
  the file.
- Each habit needs only a `name`. The other fields are described in the [API documentation](api.md).
- Other fields, such as `id` and `done`, may be present and are ignored.

## Encryption

An encrypted file holds the JSON above in `data`:

```json
{
  "app": "rhythmo",
  "version": 1,
  "encryption": {
    "cipher": "AES-256-GCM",
    "kdf": "PBKDF2-SHA256",
    "iterations": 600000,
    "salt": "<16 random bytes>",
    "iv": "<12 random bytes>"
  },
  "data": "<encrypted backup, followed by the 16-byte GCM tag>"
}
```

- `salt`, `iv` and `data` are written in Base64. Every file has a new `salt` and `iv`.
- The key is made from the password with PBKDF2, HMAC-SHA-256 and the given number of `iterations`. The
  password is UTF-8 text in Unicode form NFC.
- There is no additional authenticated data.
- The password is not saved anywhere, so a forgotten password cannot be reset.
- Browsers only allow encryption over HTTPS and on `localhost`. When you open your web application from a phone
  at an address such as `http://192.168.1.20:8080`, only files without encryption work.

`cli/model/encryption.go` and `backup-crypto.js` implement this.

## Importing

- Habits whose name you already have are skipped, ignoring upper and lower case. Nothing is overwritten,
  so importing the same file twice is safe.
- If one habit is not valid, nothing is imported.

| From            | Export                               | Import                               |
| --------------- | ------------------------------------ | ------------------------------------ |
| Website/web application | **Export** button                    | **Import** button                    |
| CLI             | `rhythmo-cli export habits.json`     | `rhythmo-cli import habits.json`     |
| REST API        | The habits from **GET** `/api/habits` | **POST** a file without encryption to `/api/habits/import` |

Habits can be personal, so take care where you keep a file that is not encrypted.
