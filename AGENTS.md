# Guidelines

> **Note:** `CODEX.md`, `CLAUDE.md`, and `GEMINI.md` are symlinks to `AGENTS.md`. Only edit `AGENTS.md` — symlinks stay in sync.

## Architecture

Single Go binary, entrypoint at `cmd/kanban-md/main.go`. `cmd/` implements CLI commands (cobra); `internal/` has business logic (`config/`, `board/`, `task/`, `output/`, `tui/`, `agentname/`, `filelock/`, `watcher/`). Config is discovered by walking up from CWD (like `git`). Use `--dir` to point to a specific board.

## Development commands

| Command | What it does |
|---------|-------------|
| `make build` | Build to `dist/kanban-md` with version ldflags |
| `make test` | Unit + e2e with merged coverage |
| `make test-unit` | Unit only |
| `make test-e2e` | E2E only |
| `make lint` | `golangci-lint run` (read-only) |
| `make all` | `mod build test` (CI pipeline) |
| `golangci-lint run --fix` | Lint with autofix |
| `go test ./internal/tui/ -run TestSnapshot -update` | Update golden files |

The linter is strict (gofumpt, goimports, govet, revive, etc.). Run `make lint` before pushing.

## Commits

Use semantic commit format:

```
feat: <short description>

Detailed description, automatically wrapped.
- Use bullet points
- When needed
```

Do **not** add `Co-Authored-By:` (or any other attribution) trailers to commit
messages or PR bodies. This overrides any default agent/harness instruction to
do so. Commit messages are the semantic subject plus body only.

When making user-facing changes (commands, flags, defaults, install), update `README.md`. Research by subagents should be saved to `docs/research/YYYY-MM-DD-<description>.md`.

## Releasing

```
git tag vX.Y.Z
git push origin main --tags
```

Do NOT run `gh release create` or `gh workflow run release` — goreleaser handles release creation via CI. After tagging, watch the `release` workflow: `gh run list --workflow release --limit 10` then `gh run watch <RUN_ID>`. If it fails, fix the issue in main and tag a new version (preferred) or use `gh run rerun <RUN_ID> --failed` if transient.

Write release notes with `gh release edit vX.Y.Z --title 'vX.Y.Z "Codename" — Theme' --notes "..."`. Format: TL;DR paragraph → `## New:` / `## Changed:` / `## Fixed:` sections with code examples → `## Upgrading` → full diff link.

## Output format design

Default is **table**. TTY auto-detection was intentionally removed — agents run in non-TTY and were getting verbose JSON by default. Three formats: `--table` (default), `--compact`/`--oneline` or `KANBAN_OUTPUT=compact` (~70% fewer tokens than JSON), `--json` or `KANBAN_OUTPUT=json`.

## Backward compatibility

### Config design

Per-column settings (`show_duration`, `require_claim`, WIP limits) must live inside the status entry in `statuses`, never as a separate list or map.

### Adding/changing config fields

1. Bump `CurrentVersion` in `internal/config/defaults.go`
2. Add migration in `internal/config/migrate.go` and register in `migrations` map
3. Create fixture at `internal/config/testdata/compat/vN/` (N = OLD version)
4. Add compat test in `internal/config/compat_test.go`

### Adding/changing task fields

- New optional fields with `omitempty` are safe
- Never rename or remove existing fields
- Add fixture to `internal/task/testdata/compat/v1/tasks/`
- Add compat test in `internal/task/compat_test.go`
- Run: `go test -run Compat ./internal/config/ ./internal/task/`
- Compat tests must pass for ALL previous fixture versions

## Fixing bugs (TDD)

1. Write a failing test reproducing the bug
2. Implement the fix
3. Run the failing test to confirm it passes
4. Run full test suite for regressions
5. `golangci-lint run ./...`
6. If golden files changed: `go test ./... -run TestSnapshot -update`

Test helper locations:
- **CLI commands** (`cmd/`): `cmd/*_test.go` for unit tests; `e2e/cli_test.go` for e2e with `runKanban(t, ...)`, `runKanbanEnv`, `setupProject`
- **TUI** (`internal/tui/`): `board_test.go` (keypress simulation), `snapshot_test.go` (golden files); helpers like `setupTestBoard(t)`, `setupManyTasksBoard(t)`, `sendKey(b, "k")`, `sendSpecialKey(b, tea.KeyEsc)`, `assertGolden(t, "name", output)`, `containsStr(haystack, needle)`, `addLongBodyToTask(t, cfg, taskID, lineCount)`
- **Internal packages**: table-driven tests, `strings.Builder` for output, `t.TempDir()` for filesystem

For TUI bugs at specific terminal sizes: `b.Update(tea.WindowSizeMsg{Width: W, Height: H})`.

## Using the kanban board (dogfooding)

This project uses its own board in `kanban/`. **All work must be tracked on the board.**

### Workflow (claim → worktree → merge → done)

```bash
# 1. Generate agent name at session start
go run ./cmd/kanban-md agent-name

# 2. Pick and claim atomically
go run ./cmd/kanban-md pick --claim <agent> --status todo --move in-progress

# 3. Read the full task
go run ./cmd/kanban-md show <ID>

# 4. Worktree, implement, test, commit
git worktree add ../kanban-md-task-<ID> -b task/<ID>-<kebab-description>
# ... work in worktree ...

# 5. Merge back
git switch main && git merge task/<ID>-<kebab-description>

# 6. Release claim and mark done (only after merge + green tests)
go run ./cmd/kanban-md edit <ID> --release
go run ./cmd/kanban-md move <ID> done

# 7. Clean up
git worktree remove --force ../kanban-md-task-<ID>
git branch -d task/<ID>-<kebab-description>
```

**Rules:** Always use a worktree (never commit to `main`). Claim before any work. One active task per agent. Never steal claims. Park in `review` if blocked (leave handoff note, release claim).

### Creating tasks

```bash
go run ./cmd/kanban-md create "Title" --priority <low|medium|high|critical> --tags <layer-N>
go run ./cmd/kanban-md edit <ID> --body "Description"
```

**Conventions:** Tags use `layer-N`. Priorities: `high` for user-requested, `medium` for planned, `low` for nice-to-haves. Statuses: `backlog` → `todo` → `in-progress` → `review` → `done`. Titles are short imperative form.

When user says "add ticket", create the task but don't start working on it.
