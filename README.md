Astro Synapse SDK
---

AstroSynapseLab SDK is a collection of reusable Go modules for building web services. Each module lives in its own directory with its own `go.mod`, so you only pull in what you need.

## Modules

| Module | Import path | Description |
| --- | --- | --- |
| `crud` | `github.com/AstroSynapseLab/sdk/crud` | ORM-agnostic `Repository[T]` interface and HTTP controller. |
| `db` | `github.com/AstroSynapseLab/sdk/db` | Database configuration, options, and `database/sql` adapters for SQLite, MySQL, and PostgreSQL. |
| `orm` | `github.com/AstroSynapseLab/sdk/orm` | ORM integration; GORM repository, migrations, and seeders under `orm/gorm`. |
| `rest` | `github.com/AstroSynapseLab/sdk/rest` | Controller based REST routing on top of `net/http`. |
| `mws` | `github.com/AstroSynapseLab/sdk/mws` | HTTP middleware helpers. |
| `socket` | `github.com/AstroSynapseLab/sdk/socket` | WebSocket server, connection and session helpers. |

`examples` is a separate module with runnable examples. It is not imported as a library.

## Install

Install only the modules you need:

```shell
go get github.com/AstroSynapseLab/sdk/crud@v0.0.2
go get github.com/AstroSynapseLab/sdk/db@v0.0.2
go get github.com/AstroSynapseLab/sdk/orm@v0.0.2
go get github.com/AstroSynapseLab/sdk/rest@v0.0.2
go get github.com/AstroSynapseLab/sdk/mws@v0.0.2
go get github.com/AstroSynapseLab/sdk/socket@v0.0.2
```

## Versioning

Modules are versioned and tagged independently, with the module directory as the tag prefix:

- `crud/vX.Y.Z`
- `db/vX.Y.Z`
- `orm/vX.Y.Z`
- `rest/vX.Y.Z`
- `mws/vX.Y.Z`
- `socket/vX.Y.Z`

For example, `rest/v0.0.2` is the `v0.0.2` release of `github.com/AstroSynapseLab/sdk/rest`.

Modules are only installable at a tagged version once that tag exists.

## Repository Layout

```
sdk/
  go.work
  go.work.sum
  crud/
    go.mod
  db/
    go.mod
  orm/
    go.mod
  rest/
    go.mod
  mws/
    go.mod
  socket/
    go.mod
  examples/
    go.mod
```

### Workspace

The root `go.work` ties the modules together for local development, so changes in one module are picked up by the others without publishing a new version.

```go
go 1.22.0

use (
	./crud
	./db
	./orm
	./rest
	./mws
	./socket
	./examples
)
```

Run Go commands from inside a module directory, ie.:

```shell
cd rest
go build ./...
```

### Module Dependencies

- `crud` is ORM-agnostic and does not depend on `db` or `orm`.
- `db` is ORM-agnostic and does not depend on `orm`.
- `orm` depends on `db` and `crud`.
- `examples` is a separate module so examples do not create dependency cycles.

## Documentation

- [DB module](db/README.md)
- [REST module](rest/README.md)
- [Examples](examples)
