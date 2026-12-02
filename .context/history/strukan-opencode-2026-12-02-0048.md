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
