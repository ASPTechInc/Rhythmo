# Rhythmo — Build better habits with rhythm

**File:** [go-setup.md](https://github.com/ASPTechInc/Rhythmo/blob/main/docs/md/go-setup.md)

Repo: [https://github.com/ASPTechInc/Rhythmo](https://github.com/ASPTechInc/Rhythmo)

---

## `go-setup.md`

Please note that Linux Ubuntu/Debian, Vim and VSCode are used as the OS and IDE in this guide. You can use any OS or IDE of your choice, but the commands may vary slightly.


## Set up a Go CLI project

### Install VSCode extensions

| Tool | Extension                                     |
| ---- | --------------------------------------------- |
| Go   | Go (by the Go Team at Google)                 |
| REST | REST Client (for testing APIs inside VS Code) |

### Install Go
Download the latest Go version at https://go.dev/dl/. Replace `1.26.12` with the latest version.

```bash
# Download Go
wget https://go.dev/dl/go1.26.12.linux-amd64.tar.gz

# Remove Old version of Go (if installed)
sudo rm -rf /usr/local/go

# Extract and Install Go
sudo tar -C /usr/local -xzf go1.26.12.linux-amd64.tar.gz

# Add Go to PATH
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc

# Verify Go Installation
go version

```

## Create Go project and initialise it with `go mod`

```bash
# Create a new directory for the project
mkdir Rhythmo && cd Rhythmo

# Create a new Go module. Replace `github.com/yourusername/Rhythmo` with your module name or repository URL
mkdir cli && cd cli
go mod init github.com/yourusername/Rhythmo/cli
touch main.go

```

Copy the code from [main.go](../../cli/main.go) into the `main.go` file you created and save it. Then run it:

```bash
go run .
```

## cobra-cli usage
```bash
# Navigate to the cli directory
cd cli
# Install cobra-cli
go install github.com/spf13/cobra-cli@latest
cobra-cli init
```
## Writing first command
```bash
# Create a new command
cobra-cli add add
cobra-cli add list
```

## Calling REST APIs

See [habits.go](../../cli/api/habits.go) for how the CLI calls the web application and the [API documentation](api.md) for every endpoint.
