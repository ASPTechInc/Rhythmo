# Makefile for Rhythmo (Go CLI + Spring Boot Web + Docker)

# Paths
WEB_DIR=web
CLI_DIR=cli

# Java
JAVA_BUILD_CMD=cd $(WEB_DIR) && ./mvnw clean package -DskipTests $(if $(NO_UPDATES),-DnoUpdates)
JAVA_RUN_JAR=$(WEB_DIR)/target/*.jar

# Set NO_UPDATES=1 to leave out the update feature, e.g. for an application store:
# make web build-cli pages NO_UPDATES=1
export NO_UPDATES

# Docker
DOCKER_COMPOSE=docker compose

# Default target
.PHONY: all
all: help

.PHONY: help
help:
	@echo "Rhythmo Dev Toolkit"
	@echo "Available targets:"
	@echo "  make web         → Build Spring Boot web application"
	@echo "  make run-web     → Run Spring Boot web application"
	@echo "  make cli         → Run Go CLI, e.g. make cli ARGS=list"
	@echo "  make build-cli   → Build Go CLI binary"
	@echo "  make db          → Start only PostgreSQL (Docker, no Compose needed)"
	@echo "  make pages       → Build the public website in dist/pages"
	@echo "  make docker-up   → Start all services (Docker)"
	@echo "  make docker-down → Stop services"
	@echo "  make tidy        → Run go mod tidy"
	@echo "  make lint        → Check Go formatting and run go vet"
	@echo "  make test        → Run Go, Java and website tests"
	@echo "  make verify      → Run lint and tests (used before each push)"
	@echo "  make test-all    → Also run the browser (Chrome) and PostgreSQL (Docker) tests"
	@echo "  make screenshots → Retake the README screenshots"
	@echo "  make notices     → Collect third-party licences in dist/"
	@echo "  make audit       → Check dependency licences"
	@echo "  make vulnerabilities → Check the CLI for known vulnerabilities"
	@echo "  make clean       → Clean builds"

.PHONY: web
web:
	@echo "Building Spring Boot web application..."
	@$(JAVA_BUILD_CMD)

.PHONY: run-web
run-web: web
	@echo "Running Spring Boot..."
	@java -jar $(JAVA_RUN_JAR)

.PHONY: cli
cli:
	@echo "Running Go CLI..."
	@cd $(CLI_DIR) && go run . $(ARGS)

.PHONY: build-cli
build-cli:
	@echo "Building Go CLI..."
	@cd $(CLI_DIR) && go build $(if $(NO_UPDATES),-tags noupdate) -o rhythmo-cli .

.PHONY: tidy
tidy:
	@echo "Running go mod tidy..."
	@cd $(CLI_DIR) && go mod tidy

.PHONY: lint
lint:
	@echo "Checking Go code..."
	@cd $(CLI_DIR) && test -z "$$(gofmt -l .)" || { echo "Run 'gofmt -w .' in $(CLI_DIR)/"; exit 1; }
	@cd $(CLI_DIR) && go vet ./... && go vet -tags noupdate ./...

.PHONY: test
test: test-cli test-web test-pages

.PHONY: test-cli
test-cli:
	@echo "Testing Go CLI..."
	@cd $(CLI_DIR) && go test ./... && go test -tags noupdate ./cmd

.PHONY: test-web
test-web:
	@echo "Testing Spring Boot web application..."
	@cd $(WEB_DIR) && ./mvnw -B -ntp verify

.PHONY: test-pages
test-pages:
	@echo "Testing website..."
	@node --test web/pages/*.test.js

.PHONY: test-browser
test-browser: pages
	@echo "Testing website in a browser..."
	@node --test web/pages/browser.test.mjs

.PHONY: test-db
test-db:
	@./scripts/test-db.sh

.PHONY: test-all
test-all: verify test-browser test-db

.PHONY: screenshots
screenshots: web
	@./scripts/screenshots.sh

.PHONY: notices
notices:
	@./scripts/third-party-notices.sh

.PHONY: pages
pages:
	@./scripts/build-pages.sh

.PHONY: verify
verify: lint test

.PHONY: audit
audit:
	@./scripts/foss_audit.sh

.PHONY: vulnerabilities
vulnerabilities:
	@cd $(CLI_DIR) && go run golang.org/x/vuln/cmd/govulncheck@latest ./...

.PHONY: db
db:
	@./scripts/start-db.sh

.PHONY: docker-up
docker-up:
	@echo "Starting Docker services..."
	@$(DOCKER_COMPOSE) up --build

.PHONY: docker-down
docker-down:
	@echo "Stopping Docker services..."
	@$(DOCKER_COMPOSE) down

.PHONY: clean
clean:
	@echo "Cleaning up..."
	@rm -f $(CLI_DIR)/rhythmo-cli
	@rm -rf $(WEB_DIR)/target
