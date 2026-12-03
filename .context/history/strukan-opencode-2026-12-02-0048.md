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

---

## Update — DB/ORM refactor (branch `new-db`)

### Decisions

- Chose **Option C** for `db`: adapters open connections with `database/sql`; GORM lives only in `orm/gorm`.
- Rejected Option A (DSN-only adapters) because adapters should still own connections and lifecycle.
- Rejected Option B (GORM inside `db`) because adapters would not be ORM-agnostic.
- Kept the migration/seeder contracts in `db` as generic interfaces. `Migrations()` returns `[]interface{}`; `orm/gorm` type-switches values to `*gormigrate.Migration`.
- Migrations run with GORM transactions because `gormigrate` passes `tx *gorm.DB` to the callbacks.
- Seeders use an opaque `engine any` parameter. `db` passes it through; `orm/gorm` supplies `*gorm.DB`; seeder implementations cast it.

### `db` changes

- Package renamed from `database` to `db`; import path is unchanged.
- Adapter interface is now `Driver()`, `DB() *sql.DB`, `Ping(ctx)`, `Close()`.
- `Database` holds `Driver`, `Conn *sql.DB`, `Migrations`, and `Seeder`; `Init/Migrate/Seed` return errors and nil-guard missing implementations.
- Adapters:
  - SQLite uses `mattn/go-sqlite3` (driver `sqlite3`, cgo).
  - MySQL uses `go-sql-driver/mysql` (driver `mysql`, default port 3306).
  - Postgres uses `jackc/pgx/v5/stdlib` (driver `pgx`, default port 5432).
- Constructors validate config and ping the database, returning wrapped errors.
- Fixed `WithConfig` to copy the config instead of rebinding a local pointer.
- Fixed the MySQL DSN bug and the missing default ports.
- Removed all GORM and gormigrate imports from `db`.

### `orm` changes

- Added `gorm.Open(database *db.Database) (*gorm.DB, error)`, which wraps the existing `*sql.DB` via `Conn` on each GORM dialector.
- `NewRepository`, `NewGormMigrator`, and `NewGormSeeder` take `*db.Database` and return errors.
- `GormMigrator` implements `db.Migrator`; `AddMigrations` accepts `[]interface{}` and collects unsupported types as `Run()` errors.
- `GormSeeder` implements `db.ORMSeeder`.
- GORM drivers are direct `orm` requirements; added a local `rest` replace so `GOWORK=off` builds do not pull the published cycle.

### Deferred work

- `gorm.Open` is still called once per repository/migrator/seeder. It reuses the same `*sql.DB` pool but repeats ping/version initialization and creates separate callback registries. Future change: open once and pass `*gorm.DB` into constructors.
- Existing `GormMigrator` follow-ups: `Run()` still prints errors with `fmt.Printf`; `migrateModels` shares one `stmt` across rollback closures and parses `&model` (pointer to interface).
- `GormSeeder.Run` skips non-`ErrRecordNotFound` lookup errors.

### Style rule

- Added to `AGENTS.md`: no single-letter identifiers for variables, parameters, receivers, or loop indices. A repo-wide sweep was applied.

### Verification

- `crud`, `db`, `orm`, `rest`, `mws`, `socket`, and `examples` all pass `go build ./...`.
- `db` and `orm` also pass `GOWORK=off go build ./...`.
- No GORM references remain under `db/`.
- Examples were updated to the current API; `db/README.md` was added and the root `README.md` was updated.

### Current state

- Branch: `new-db`.
- Documentation added and committed.
- Library modules tagged `v0.0.2` (`crud`, `db`, `orm`, `rest`, `mws`, `socket`); `examples` is not tagged.
