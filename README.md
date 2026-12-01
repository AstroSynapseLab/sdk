SDK
---

AstroSynapseLab SDK is a collection of reusable Go modules for building web services. Each module lives in its own directory with its own `go.mod`, so you only pull in what you need.

## Modules

| Module | Import path | Description |
| --- | --- | --- |
| `crud` | `github.com/AstroSynapseLab/sdk/crud` | Generic repository and database helpers. |
| `rest` | `github.com/AstroSynapseLab/sdk/rest` | Controller based REST routing on top of `net/http`. |
| `mws` | `github.com/AstroSynapseLab/sdk/mws` | HTTP middleware helpers. |
| `socket` | `github.com/AstroSynapseLab/sdk/socket` | WebSocket server, connection and session helpers. |

## Install

Install only the modules you need:

```shell
go get github.com/AstroSynapseLab/sdk/crud@v0.0.1
go get github.com/AstroSynapseLab/sdk/rest@v0.0.1
go get github.com/AstroSynapseLab/sdk/mws@v0.0.1
go get github.com/AstroSynapseLab/sdk/socket@v0.0.1
```

## Versioning

Modules are versioned and tagged independently, with the module directory as the tag prefix:

- `crud/vX.Y.Z`
- `rest/vX.Y.Z`
- `mws/vX.Y.Z`
- `socket/vX.Y.Z`

For example, `rest/v0.0.1` is the `v0.0.1` release of `github.com/AstroSynapseLab/sdk/rest`.

## Repository Layout

```
sdk/
  go.work
  go.work.sum
  crud/
    go.mod
  rest/
    go.mod
  mws/
    go.mod
  socket/
    go.mod
```

### Workspace

The root `go.work` ties the modules together for local development, so changes in one module are picked up by the others without publishing a new version.

```go
go 1.22.0

use (
	./crud
	./rest
	./mws
	./socket
)
```

Run Go commands from inside a module directory, ie.:

```shell
cd rest
go build ./...
```

## Documentation

- [REST module](rest/README.md)
- [REST examples](rest/examples)
