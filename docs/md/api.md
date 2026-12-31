# Rhythmo — Build better habits with rhythm

**File:** [api.md](https://github.com/ASPTechInc/Rhythmo/blob/main/docs/md/api.md)

Repo: [https://github.com/ASPTechInc/Rhythmo](https://github.com/ASPTechInc/Rhythmo)

---

# Rhythmo REST API

This is the REST API for the Rhythmo Spring Boot backend. It exposes endpoints to manage user habits.

## Base URL

```bash
http://localhost:8080/api/habits
```

The CLI takes the address without `/api/habits`, from `API_URL` or a flag:

```bash
go run . list --api http://localhost:8080
```
---

## Endpoints

| Method and path                       | What it does                                                       |
| ------------------------------------- | ------------------------------------------------------------------ |
| **GET** `/api/habits`                 | Get all habits                                                     |
| **GET** `/api/habits/{id}`            | Get one habit                                                      |
| **GET** `/api/habits/name/{name}`     | Get the first habit with this name                                 |
| **GET** `/api/habits/category/{name}` | Get the habits in a category                                       |
| **GET** `/api/habits/status/{status}` | Get habits that are `active`, `paused`, `completed` or `abandoned` |
| **POST** `/api/habits`                | Create a habit. Answers `201 Created`                              |
| **POST** `/api/habits/import`         | Add the habits from a [backup file](backup-format.md)              |
| **PUT** `/api/habits/{id}`            | Change a habit. Fields you leave out keep their value              |
| **PUT** `/api/habits/{id}/done`       | Mark a habit as done today or add `?date=2026-12-30`               |
| **DELETE** `/api/habits/{id}`         | Delete a habit. Answers `204 No Content`                           |
| **GET** `/api/updates`                | Ask GitHub whether there is a newer version of Rhythmo             |

### Habit

```json
{
  "id": 1,
  "name": "Exercise",
  "description": "Stay fit and healthy!",
  "category": "Fitness",
  "priority": "Medium",
  "status": "active",
  "frequency": "weekly",
  "reminder": "07:00:00",
  "startDate": "2026-09-15",
  "endDate": null,
  "lastDone": "2026-12-30",
  "streak": 3,
  "done": true,
  "createdAt": "2026-09-15T08:00:00",
  "updatedAt": "2026-12-30T10:00:00"
}
```

- `streak` counts the days, weeks (from Monday) or months in a row, depending on `frequency`. It is 0 once a whole one has been missed.
- `done` is true when the habit has been done in the current day, week or month.
- `id`, `done`, `createdAt` and `updatedAt` are set by the server.

### Create a habit

Only `name` is required. `frequency` can be `daily` (the default), `weekly` or `monthly`, `priority` can be `low`, `medium` or `high` and a new `category` is created if needed.

```bash
curl -X POST http://localhost:8080/api/habits -H "Content-Type: application/json" \
  -d '{"name": "Exercise", "frequency": "weekly", "category": "Fitness"}'
```

### Mark a habit as done

```bash
curl -X PUT http://localhost:8080/api/habits/1/done
```

The date cannot be in the future or before the last completion.

### Check for updates

```json
{ "current": "1.0.0", "latest": "1.1.0", "available": true, "url": "https://github.com/ASPTechInc/Rhythmo/releases/tag/v1.1.0" }
```

GitHub's answer is kept for an hour. Rhythmo answers `502 Bad Gateway` if GitHub cannot be reached. A web application built with `NO_UPDATES=1` does not have this endpoint.

### Errors

Errors are JSON with a `detail` message:

```json
{ "status": 404, "title": "Not Found", "detail": "No habit has the ID 99." }
```
---

## Future improvements
### Core Functionality (Foundation)

- **Data Management**
  - Keep a history of completions, so that a missed day can be filled in later

- **User Management**
  - Spring Security for authentication (JWT or session)
  - User-specific habits

- **Habit Tracking**
  - Skip a habit without losing its streak

---

### Enhanced User Experience (Growth)

- **Analytics & Visualisation**
  - Habit completion history
  - Track time spent per habit

  - Handle habit analytics, such as tracking the success rate, tracking the completion rate, etc.

  - Add a calendar heatmap like GitHub streaks

- **Reminders & Notifications**
  - Handle reminders, notifications, etc.

  - Handle habit reminders, such as sending reminders for a habit, snoozing reminders for a habit, etc.

  - Handle habit notifications, such as sending notifications for a habit, snoozing notifications for a habit, etc.

---

### Expansion & Engagement (Scaling)

- **Gamification & Social Features**
  - Handle habit gamification, such as adding points for completing a habit, adding badges for completing a habit, etc.

  - Handle habit challenges, such as creating a challenge for a habit, joining a challenge for a habit, etc.

  - Handle habit rewards, such as adding rewards for completing a habit, redeeming rewards for completing a habit, etc.

  - Handle habit penalties, such as adding penalties for skipping a habit, redeeming penalties for skipping a habit, etc.

  - Handle habit sharing, such as sharing a habit with a friend, sharing a habit with a group, etc.

- **Integration & Synchronisation**
  - Handle habit synchronisation, such as syncing a habit with a calendar, syncing a habit with a task manager, etc.
  - Handle habit integration, such as integrating a habit with a fitness tracker, integrating a habit with a health application, etc.

---

### Platform Expansion (Future Development)
- **Mobile Development**
  - Build a mobile application later using Kotlin or Flutter and sync with backend

- **Feature Expansion**
  - Expansion from habits to lifestyle, journalling, routines, etc.

- **Performance Enhancements**
  - Add concurrency later to process multiple habits or reminders.

---
