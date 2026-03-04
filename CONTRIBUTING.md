# Contributing

This document will help developers contribute to this repo.

## Prerequisites

- Go 1.25+
- [Task](https://taskfile.dev/) (task runner)
- Node.js (for Prettier formatting via npx)
- [jq](https://jqlang.github.io/jq/) (JSON processing for ETL workflows)

## Tasks

Run `task --list` to see available tasks:

```sh
task gate        # Run all gate tasks (fmt, test, build)
task fmt         # Format all code (Go and Prettier)
task test        # Run all Go tests
task coverage    # Run Go tests with coverage analysis
task build       # Build Go binaries from source
task shell:docs  # Generate markdown documentation for shell scripts
```

## Project Layout

```
go.mod
go.sum
Taskfile.yaml
.editorconfig
.gitignore
.prettierrc
CLAUDE.md
README.md
cmd/<name>/main.go    # CLI entry point (one per binary)
*.go                  # root-level library source files
*_test.go             # co-located test files
shell/                # shell scripts for managing the project
badges/               # generated SVG badge artifacts
build/                # compiled binaries (gitignored)
```

- Put library code in the **root package** unless the project is large enough to warrant
  `internal/` or multiple packages.
- Each CLI binary gets its own directory under `cmd/`. The directory name becomes the binary name.
- Test files live next to the source they test, named `*_test.go`.

## Packages & Modules

Always prefer the [standard library](https://pkg.go.dev/std) first. Go uses Go Modules for
dependency management.

- [`go.mod`](./go.mod) -- declares the module path and dependencies
- [`go.sum`](./go.sum) -- checksums for dependency verification

```sh
# add a dependency
go get github.com/some/package
# clean up unused dependencies
go mod tidy
```

Search for packages at [pkg.go.dev](https://pkg.go.dev/).

**Import conventions**: prefer direct GitHub imports (e.g., `github.com/user/repo`) over legacy
redirect services like `gopkg.in`. Use whatever path the module declares in its `go.mod`.

## Formatting & Testing

Run formatters after editing source files:

- `.go` -- `go fmt ./...`
- `.md`, `.json` -- `npx prettier --write <file>`

Or simply run `task fmt` to format everything.

Run tests after changes:

```sh
task test
```

## Shell Scripts

Read `--help` documentation for all shell script context:

```sh
task shell:docs
```
