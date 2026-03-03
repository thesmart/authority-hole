# Agent Instructions

This is a Go project. See [README.md](./README.md) for project specification and
[CONTRIBUTING.md](./CONTRIBUTING.md) for development workflow.

## Init

If `go.mod` does not already exist:

```sh
go mod init github.com/thesmart/authority-hole
```

Never create these files, they are managed by `go mod`:

- `go.mod`: module path, Go version, and direct dependencies
- `go.sum`: lockfile of cryptographic hashes for every dependency
