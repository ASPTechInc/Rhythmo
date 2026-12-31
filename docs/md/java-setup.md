# Rhythmo — Build better habits with rhythm

**File:** [java-setup.md](https://github.com/ASPTechInc/Rhythmo/blob/main/docs/md/java-setup.md)

Repo: [https://github.com/ASPTechInc/Rhythmo](https://github.com/ASPTechInc/Rhythmo)

---

## `java-setup.md`

Please note that Linux Ubuntu/Debian, Vim, Curl and VSCode are used as the OS and IDE in this guide. You can use any OS or IDE of your choice, but the commands may vary slightly.

## Create a Java Spring Boot REST API

### Prerequisites

Follow the [Go setup](go-setup.md) guide to set up the Go CLI first.

### Install VSCode extensions

| Tool        | Extension                          |
| ----------- | ---------------------------------- |
| Java        | Extension Pack for Java            |
| Maven       | Maven for Java                     |
| Spring Boot | Spring Boot Extension Pack         |

### Install the JDK

```bash
sudo apt update
sudo apt install openjdk-17-jdk

# Set JAVA_HOME environment variable
echo 'export JAVA_HOME=/usr/lib/jvm/java-17-openjdk-amd64' >> ~/.bashrc
source ~/.bashrc

# Verify Java installation
java -version
```

Maven does not need to be installed, because the project includes the Maven wrapper (`mvnw`).

## Create Spring Boot project

```bash
# Navigate to the project directory
cd Rhythmo

# Create a new directory for the Java project
mkdir web && cd web

# Create a new Spring Boot project using curl
curl https://start.spring.io/starter.zip \
  -d type=maven-project \
  -d dependencies=web,devtools,thymeleaf,data-jpa,h2 \
  -d name=rhythmo-web \
  -o web.zip && unzip web.zip && rm web.zip
```

Create a basic controller by copying the code from [HomeController.java](../../web/src/main/java/com/rhythmo/app/controller/HomeController.java). Then run the web application:

```bash
./mvnw spring-boot:run
```

## Errors and solutions

### VSCode does not recognise changes in the project structure

- **Cause:** VSCode does not always recognise changes in the project structure immediately, especially after creating new files or directories.
- **Solution:** Refresh the project structure:

1. Open the Command Palette (Ctrl+Shift+P or Cmd+Shift+P on macOS).
2. Type **Java: Clean Java Language Server Workspace** and select it.
3. Restart VSCode.

Or run the following in `web/`:

```bash
./mvnw clean install
```

## Next steps

- [architecture.md](architecture.md) shows where the models, repositories and REST controllers are.
- [api.md](api.md) describes the REST API.
