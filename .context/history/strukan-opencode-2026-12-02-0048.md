# SDK Restructure and REST Fixes — 2026-12-02

## Summary

Reworked `AstroSynapseLab/sdk` into four independent Go modules with a root workspace, fixed controller consistency in `rest`, published `v0.0.1` tags, and updated the documentation.

## Key changes

### REST controller model

- Found the CRUD controller bug: embedded `Controller.Router` was nil, causing `Route.Map` to panic.
- Made controller methods value receivers across `Controller`, `RestController`, and `CRUD`.
- Changed `RestHandler.Run()` to have no return value; `Controller.Run()` is now empty.
- Changed `Route.Map` to use `route.mappedPaths` instead of `ctrl.Router.CurrentRoute.mappedPaths`.
- Changed `Router.ServeHTTP` to use a local handler; it no longer reassigns `StripSlash` on every request.
- Kept router initialization in `NewCRUDController(router, repo)` so custom `Run()` routes work.

### Module restructure

- Split the repo into four modules:
  - `github.com/AstroSynapseLab/sdk/crud`
  - `github.com/AstroSynapseLab/sdk/rest`
  - `github.com/AstroSynapseLab/sdk/mws`
  - `github.com/AstroSynapseLab/sdk/socket`
- Set all modules to Go `1.22.0`.
- Added and committed root `go.work` and `go.work.sum`.
- Added local replace directives for workspace development:
  - `rest` → `../crud`
  - `mws` → `../rest`, `../crud`
- Added `socket/go.mod` with `gorilla/websocket v1.5.3`.
- Updated all imports, examples, and README links to the new module paths.
- Pushed tags: `crud/v0.0.1`, `rest/v0.0.1`, `mws/v0.0.1`, `socket/v0.0.1`.

### SQLite

- Fixed `crud/database/adapters/sqlite.go`: `open()` now uses `adapter.config.DSN` first and falls back to `DBName` only when `DSN` is empty.

### Documentation

- Added a root `README.md` using the existing `rest/README.md` as the style reference.
- Rewrote `rest/README.md` against the current API.
- Opened and merged PR #1: `docs: add root README and update rest README to current API`.
- Merge commit: `a746628`.

## Verification

- `go build ./...` passed in all four modules.
- Also verified with `GOWORK=off` per module.
- Tests and formatting were intentionally out of scope for this round.

## Repo state

- Documentation branch: `docs/readmes`.
- PR #1 merged into `master`.
- Local `master`/`origin/master` may need a fetch/pull to pick up the merge commit.

---

## Update — CRUD/DB/ORM split and build stabilization (branch `new-crud`)

The module structure below supersedes the earlier four-module layout.

### Current module layout

```text
crud/       Repository[T] interface + ORM-agnostic HTTP Controller[T]
db/         DB config/options, Database, and sqlite/postgres/mysql adapters
orm/        GORM implementation under orm/gorm
rest/       Router, Controller, Session only
mws/        middleware helpers
socket/     WebSocket server/session helpers
examples/   separate examples module
```

Root `go.work` uses all seven modules: `crud`, `db`, `orm`, `rest`, `mws`, `socket`, `examples`.

### CRUD design

- `crud/repo.go` now contains only the `Repository[T]` interface.
- `crud/controller.go` depends only on `Repository[T]`:
  `Controller[T]` embeds `rest.Controller` and is ORM-agnostic.
- The `ORM` interface was removed from `crud`; the controller does not need it.
- `crud.NewController` does not need an explicit type argument: type inference works because interface inference is enabled for Go 1.21+ (modules target Go 1.22.0).
- Design notes for later:
  - A concrete ORM-backed base repo should be named separately (e.g. `BaseRepository[T]`) if it is added to `crud`.
  - The ORM contract belongs in `orm`, not `crud`.
  - `db` should remain connection/config only and should not be passed into the repository constructor.

### DB/ORM layout

- `db` module root package is `database` (module path `github.com/AstroSynapseLab/sdk/db`).
- `db` still contains GORM-specific types today; making it fully ORM-agnostic is future work.
- GORM-specific repository, migrator, and seeder live under `orm/gorm`.
- `orm/go.mod` requires `db` and `crud`; `crud` does not depend on `db` or `orm`.
- Examples were moved out of library modules into the `examples` module to avoid `crud -> orm -> crud` dependency cycles.

### Build fixes

- Fixed `db` imports to use module root `github.com/AstroSynapseLab/sdk/db`.
- Fixed `orm/gorm` imports to use `sdk/db` and `sdk/crud`.
- Fixed example imports to use `sdk/db`, `sdk/db/adapters`, and `sdk/orm/gorm`.
- Added `examples/go.mod` and `examples/go.sum`.
- Removed stale `crud` dependencies from `db` and `mws`; added the required `crud` dependency to `orm`.

### Verification

- `go build ./...` passed in all seven modules:

```text
crud     exit 0
db       exit 0
orm      exit 0
rest     exit 0
mws      exit 0
socket   exit 0
examples exit 0
```

- No tests or formatting were run for this step.

### Current state

- Branch: `new-crud`.
- Changes are uncommitted.
- Next step: commit on `new-crud` and merge into `dev`.
