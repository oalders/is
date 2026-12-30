# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

`is` is a Go-based CLI tool that serves as an inspector for your environment. It allows users to check various system attributes like OS details, CLI versions, battery status, audio levels, environment variables, and more. The tool uses exit codes (0 for success, 1 for failure) to enable scripting and conditional execution.

## Development Commands

### Build and Run
```bash
# Build the project
go build -o is .

# Run directly with Go
go run . --help

# Build using the container script (requires Docker)
./bin/container-build
```

### Testing
```bash
# Run all Go tests
go test ./...

# Run specific tests
go test ./compare
go test ./parser

# Run BATS integration tests (requires bash and bats)
apk add bash  # if running in Alpine container
bats test/
```

### Code Quality
```bash
# Format code with gofumpt
gofumpt -w **/*.go

# Format imports
goimports -w **/*.go

# Run linter
golangci-lint run -c .golangci.yaml

# Run all code quality tools via precious
precious lint
precious tidy
```

### Container Development
```bash
# Start development environment
docker compose run --rm dev sh

# Build inside container
./bin/container-build
```

### Releasing

```bash
# Bump version in main.go, README.md, and test/is.bats in one step
./bin/bump-version.sh <old-version> <new-version>

# Release hooks (before.hooks in .goreleaser.yaml) fail if this changes go.mod/go.sum
go mod tidy

# Commit, tag, and push — GoReleaser handles the rest via CI
git add main.go README.md test/is.bats go.mod go.sum
git commit -m "Bump version to <new-version>"
git tag v<new-version>
git push && git push origin v<new-version>
```

### Go Version

In `go.mod`, the `go` directive is the minimum supported Go version; the
`toolchain` line is what CI and release builds use (setup-go reads it via
`go-version-file: go.mod`). Dependabot doesn't bump the `toolchain` line, so
bump it by hand to the latest patch of a supported Go release (see go.dev/dl):
`go get toolchain@go1.X.Y && go mod tidy`.

The dev image in `docker-compose.yml` uses the same Go version as the
`toolchain` line. When you bump `toolchain`, update the image tag and its
`@sha256` digest (the `Digest:` line of
`docker buildx imagetools inspect golang:<X.Y.Z>-alpine`). When Dependabot
bumps the image to a new Go version, bump `toolchain` to match; a digest-only
bump needs no toolchain change. `precious lint --all` fails when the image and
`toolchain` versions differ (or the `go` directive, when `go mod tidy` has
dropped a `toolchain` line equal to it).

## Architecture

### Core Structure
- **main.go**: Entry point using Kong CLI parser, defines all top-level commands
- **api.go**: Type definitions for all CLI command structures and validation
- **types/types.go**: Common types including Context struct used throughout
- **Command handlers**: Each top-level command (arch, audio, battery, cli, fso, os, there, user, var, known) has its own .go file

### Key Packages
- **age/**: Time-based comparisons for files and commands
- **attr/**: Attribute extraction utilities  
- **audio/**: Audio level and mute status detection
- **battery/**: Battery information retrieval
- **command/**: Command execution with output capture
- **compare/**: Value comparison logic (string, numeric, version, etc.)
- **mac/**: macOS-specific functionality
- **ops/**: Operation definitions and mappings
- **os/**: Operating system detection and information
- **parser/**: CLI output parsing and version extraction
- **reader/**: File reading utilities
- **version/**: Version comparison utilities

### Command Categories
1. **System Info**: `arch`, `os`, `audio`, `battery`, `user`
2. **CLI Tools**: `cli version`, `cli age`, `cli output`, `there`
3. **Files**: `fso age`
4. **Environment**: `var`
5. **Information Display**: `known` (prints values without comparisons)

### Comparison Operators
The tool supports various comparison operators: `eq`, `ne`, `gt`, `gte`, `lt`, `lte`, `in`, `like` (regex), `unlike` (inverse regex)

### Testing Strategy
- Unit tests for individual packages (`*_test.go`)
- Integration tests using BATS framework in `test/` directory
- Test data in `testdata/` directory

### Key Design Patterns
- Kong-based CLI parsing with struct tags for command definitions
- Context pattern for passing debug flags and success state
- Modular architecture with separate packages for different functionalities
- Exit code based success/failure for shell scripting integration