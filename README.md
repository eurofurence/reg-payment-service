# reg-payment-service

<img src="https://github.com/eurofurence/reg-payment-service/actions/workflows/go.yml/badge.svg" alt="test status"/>

## Overview

A backend service
Implemented in go.

## Command line arguments

```sh
./main --config path/to/config.yaml
```

| Flag | Environment variable | Purpose |
| --- | --- | --- |
| `--config`, `-c` | `CONFIG_FILE` | Path to the required configuration file |
| `--migrate-database`, `-m` | `MIGRATE_DATABASE` | Run database migrations before startup |
| `--ecs-json-logging` | `ECS_JSON_LOGGING` | Enable JSON logging |

Both switches default to false. Command line flags take precedence over environment
variables. For example, `--migrate-database=false` overrides `MIGRATE_DATABASE=true`.
Single-dash names such as `-config` still work. Use `--help` or `-h` to see all options.

## Installation

This service uses go modules to provide dependency management, see `go.mod`.

To install required dependencies run `go mod download`

If you place this repository OUTSIDE of your gopath, `go build cmd/main.go` and `go test ./...` will download all
required dependencies by default.

In order to generate mocks, the service is using https://github.com/matryer/moq. Install the binary via `go install github.com/matryer/moq@latest`

## Open Issues and Ideas

We track open issues as GitHub issues on this repository once it becomes clear what exactly needs to be done.
