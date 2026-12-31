# Rhythmo — Build better habits with rhythm

**File:** [architecture.md](https://github.com/ASPTechInc/Rhythmo/blob/main/docs/md/architecture.md)

Repo: [https://github.com/ASPTechInc/Rhythmo](https://github.com/ASPTechInc/Rhythmo)

---

# Project Structure
This file outlines the structure of the Rhythmo project, including the directory layout and the purpose of each component.

```markdown
rhythmo/
├── .github/                            ← GitHub Actions workflows
│   └── workflows/
│       ├── ci.yml                      ← CI workflow
│       ├── foss_audit.yml              ← Licence checks
│       ├── pages.yml                   ← Publishes the website
│       └── release.yml                 ← GitHub releases
├── cli/                                ← Go CLI tool
|   ├── api/                            ← Handles HTTP calls to Java backend
│   |   └── habits.go
|   ├──cmd/                             ← Cobra CLI commands
│   |  ├── add.go
│   |  ├── list.go
│   |  └── root.go
|   ├── config/                         ← Loads environment variables
│   |   ├── env.go
│   |   └── version.go
|   ├── db/                             ← Reads and writes PostgreSQL directly
│   |   └── db.go
|   ├── model/                          ← Shared Go structs and streak rules
│   |   ├── habit.go
│   |   ├── backup.go, encryption.go    ← Backup files
│   |   └── streak.go
|   ├── update/                         ← Optional updates from GitHub releases
|   ├── main.go                         ← Main entrypoint
|   └── go.mod                          ← Go module file
├── docs/                               ← Documentation
│   ├── api.md                          ← API documentation
│   ├── architecture.md                 ← Architecture overview
│   ├── cli.md                          ← CLI documentation
│   ├── full-stack-walkthrough.md       ← Full-stack walkthrough
│   ├── go-setup.md                     ← Go setup instructions
│   └── java-setup.md                   ← Java setup instructions
│
├── scripts/                            ← Helper scripts
│   ├── build-pages.sh                  ← Builds the public website
│   ├── init.sql                        ← Creates the tables, priorities and categories
│   ├── sample-data.sql                 ← Sample habits for development
│   ├── screenshots.sh, screenshots.mjs ← Take the screenshots in the README
│   ├── start-db.sh                     ← Starts PostgreSQL with Docker
│   ├── temp-db.sh                      ← Temporary database for tests and screenshots
│   ├── test-db.sh                      ← Tests with a temporary PostgreSQL database
│   └── third-party-notices.sh          ← Collects licences for releases
├── web/                                ← Java Spring Boot web application
│   ├── pages/                          ← Browser storage for the public website
│   ├── src/
│   │   ├── main/
│   │   │   ├── java/                   ← Java source code
│   │   │   └── resources/              ← Static files (HTML, CSS, JS)
│   │   └── test/                       ← Java test code
│   └── pom.xml                         ← Maven build file
├── .gitignore                          ← Git ignore file
├── .env                                ← Environment variables
├── CONTRIBUTING.md                     ← Contribution guidelines
├── LICENSE                             ← Licence information
├── README.md                           ← Project overview
```

## Java web package layout

```markdown
web/src/main/java/com/rhythmo/app/
├── controller/            ← MVC & REST controllers
│   ├── AboutController.java   ← Version and licence for the settings window
│   ├── ApiExceptionHandler.java
│   ├── ErrorHandlerController.java
│   ├── HabitController.java
│   ├── HomeController.java
│   ├── SecurityFilter.java    ← Refuses requests that other websites could make
│   └── UpdateController.java  ← Checks for new versions (left out with NO_UPDATES=1)
├── model/                 ← Data entities
│   ├── Habit.java, HabitCategory.java, HabitPriority.java, HabitStatus.java
│   ├── HabitRequest.java  ← What clients can send
│   └── Streaks.java       ← Streak rules
├── repository/            ← JPA repository interfaces
│   ├── HabitCategoryRepository.java
│   ├── HabitPriorityRepository.java
│   └── HabitRepository.java
├── service/               ← Business logic
├── RhythmoApplication.java ← Main entrypoint and application class
```


| Type             |      File                 |      Path                   |
|------------------|:-------------------------:|:---------------------------:|
| Entity/Model     | `Habit.java`              | com.rhythmo.app.model       |
| Repository       | `HabitRepository.java`    | com.rhythmo.app.repository  |
| REST Controller  | `HabitController.java`    | com.rhythmo.app.controller  |
