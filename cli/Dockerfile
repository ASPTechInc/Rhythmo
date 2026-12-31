# Builds the Go CLI. Run from the project root:
# docker build -t rhythmo-cli cli

# Stage 1: Build the CLI
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# A container is updated by pulling a new image, so the CLI does not need to update itself
RUN CGO_ENABLED=0 go build -tags noupdate -trimpath -ldflags="-s -w" -o /rhythmo-cli .

# Stage 2: Create the runtime image
FROM alpine:3.25
RUN addgroup -S rhythmo && adduser -S rhythmo -G rhythmo
COPY --from=build /rhythmo-cli /usr/local/bin/rhythmo-cli
USER rhythmo
ENTRYPOINT ["rhythmo-cli"]
CMD ["--help"]
