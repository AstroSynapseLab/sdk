# Agent Workflow — AstroSynapseLab/sdk

## Roles

- **opencode is the analysis and verification agent.** It reads, plans, diagnoses, runs commands, inspects diffs, runs builds/tests, manages Herdr, and writes docs/history.
- **Claude Code agents do all coding and file edits.** Delegate coding assignments to one or more Claude agents through Herdr.
- opencode may write code only when Claude is unavailable or has exhausted its tokens.

## Herdr setup

- Workspace: **Astro Synapse**
- Tab: **SDK**
- Agents: `claude-sdk-1`, `claude-sdk-2`

Send work with:

```bash
herdr agent prompt <agent-name> "<prompt>"
```

Do not use `--wait` unless the user asks to block.

## Delegation rules

- Every coding assignment goes to Claude first.
- Keep prompts narrow and explicit: exact scope, files, constraints, and stop condition.
- Claude must not redesign, expand scope, add tests, run formatters, or touch git unless explicitly requested.
- For independent work, split it across multiple Claude agents; otherwise use one agent to avoid conflicting edits.
- If Claude is blocked on a prompt or permission dialog, inspect it, resolve it if safe, and report back.

## Verification

- After Claude reports completion, opencode verifies the diff, checks for unintended changes, and runs the relevant builds.
- This is a multi-module workspace. Run commands inside each module, not from the repository root:

```bash
cd crud     && go build ./...
cd db       && go build ./...
cd orm      && go build ./...
cd rest     && go build ./...
cd mws      && go build ./...
cd socket   && go build ./...
cd examples && go build ./...
```

- Tests and formatting only when explicitly requested.
- Do not commit, merge, push, or tag unless the user explicitly asks.

## Code style

- Never use single-letter identifiers for variables, parameters, receivers, or loop indices. Use descriptive names instead: `database`, `adapter`, `migrator`, `connection`, `index`, etc.
- This includes method receivers: write `func (database *Database) Run()`, not `func (d *Database) Run()`.

## Current design notes

- `crud` contains the ORM-agnostic `Repository[T]` interface and `Controller[T]`. It must not depend on `db` or `orm`.
- `db` owns database configuration, options, adapters, and generic migration/seeder contracts. It must not import an ORM; adapters use `database/sql`.
- `orm` owns ORM integration; GORM currently lives under `orm/gorm`.
- `rest` contains router/controller/session primitives only.
- `examples` is a separate module so examples do not create dependency cycles.
