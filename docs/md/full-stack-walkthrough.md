# Rhythmo — Build better habits with rhythm

**File:** [full-stack-walkthrough.md](https://github.com/ASPTechInc/Rhythmo/blob/main/docs/md/full-stack-walkthrough.md)

Repo: [https://github.com/ASPTechInc/Rhythmo](https://github.com/ASPTechInc/Rhythmo)

---

## `full-stack-walkthrough.md`

## How the Go CLI talks to the Spring Boot API

**Rhythmo** has two main components: a **Go CLI** application and a **Spring Boot API**. They interact via Hypertext Transfer Protocol (HTTP) requests.

The Go command-line interface (CLI) communicates with the Spring Boot application programming interface (API) by making Representational State Transfer (REST) requests to its endpoints. These requests fetch, create, update and delete habits.

### Go CLI

- It uses the `net/http` package to send requests to the Spring Boot API when `API_URL` is set.
- It uses the `pgx` package to connect directly to PostgreSQL when `API_URL` is empty.

### Spring Boot API

- Controllers manage the routes and services handle the business logic.
- It uses **JPA** and **PostgreSQL** to store the habits.

The data exchanged between them is in **JSON format**.

## How to run both sides

You need Go, a JDK and Docker. See [Requirements](/README.md#requirements).

### 1. Set up the project

```bash
git clone https://github.com/ASPTechInc/Rhythmo.git
cd Rhythmo
cp .env.example .env
./scripts/start-db.sh
```

`.env` holds the database settings and the address of the web application. To use your PostgreSQL server, change these values:

```bash
DB_USER=<your_db_user>
DB_PASSWORD=<your_db_password>
DB_HOST=<your_db_host>
DB_PORT=<your_db_port>
DB_NAME=<your_db_name>
```

### 2. Run the Spring Boot API

```bash
cd web
./mvnw spring-boot:run
```

It starts at `http://localhost:8080`. It reads the same `DB_*` names from environment variables and its default values match the Docker database.

### 3. Run the Go CLI

In another terminal, from the project folder:

```bash
cd cli
go run . list
```

## How they are connected

| Request                   | What it does     | CLI command |
| ------------------------- | ---------------- | ----------- |
| `GET /api/habits`         | Get all habits   | `list`      |
| `POST /api/habits`        | Create a habit   | `add`       |
| `PUT /api/habits/1`       | Change a habit   | `edit`      |
| `PUT /api/habits/1/done`  | Mark it as done  | `done`      |
| `DELETE /api/habits/1`    | Delete a habit   | `delete`    |

The [API documentation](api.md) lists every endpoint. Both sides use the same PostgreSQL database, so they show the same habits.

## Example

Add a habit with the CLI:

```bash
$ go run . add "Exercise" --category Health
Added [5] Exercise
```

The CLI sends this request:

```bash
curl -X POST http://localhost:8080/api/habits -H "Content-Type: application/json" \
  -d '{"name": "Exercise", "category": "Health"}'
```

The API answers with the new habit. Some fields are left out here:

```json
{
  "id": 5,
  "name": "Exercise",
  "category": "Health",
  "status": "active",
  "frequency": "daily",
  "streak": 0,
  "done": false
}
```
