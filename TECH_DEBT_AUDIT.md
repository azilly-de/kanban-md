# Tech Debt Audit: kanban-md

> Generated: 2026-06-14 (updated 2026-07-09)
> Scope: Full repository audit across 7 dimensions + extras.
> Total: 11,481 LOC prod (72 files) / 28,158 LOC test (79 files) / 2.5x test:prod ratio

---

## 1. Architecture & Coupling

**Score: 8/10 — Good**

### Strengths
- Clean package layering: `cmd/` → `internal/{board,config,task,output,tui,...}`. No circular dependencies.
- `internal/clierr` provides structured error types with machine-readable codes — excellent for agent consumption.
- Config follows a `MutableConfig` pattern with mutation tracking (`IsDirty()`, `Save()`), well done.
- File lock + watcher are cleanly separated into their own packages.
- `output.Format` detection via `output.Detect()` centralizes flag/env logic.

### Issues

| Severity | Finding | Location |
|----------|---------|----------|
| High | `render.go` is the new god file (646 LOC, 8 responsibilities) | `internal/tui/render.go` |
| Medium | `skill.go` embeds a full TUI `selectModel` in a cobra command file (619 LOC) | `cmd/skill.go:490-576` |
| Medium | `edit.go` at 596 LOC with 25+ flags is a monolithic command | `cmd/edit.go` |
| Info | `render.go` `wrapTitle` and `wrapTitle2` are nearly identical — missed dedup opportunity | `internal/tui/render.go:231-320` |

### Recommendations
- Extract TUI rendering into sub-files in `internal/tui/render/` or split: `card.go`, `detail.go`, `help.go`, `dialog.go`
- Move `selectModel` from `cmd/skill.go` into `internal/tui/` or `internal/widget/`
- Consider extracting `edit.go` field validation into reusable helpers

---

## 2. Test Coverage & Quality

**Score: 7/10 — Great overall, with recent improvements**

### Overall: 92.9% statements

### Packages with coverage gaps

| Package | Coverage | Notes |
|---------|----------|-------|
| `cmd/import.go` | ~57% | Core functions now tested: `validateImportSpec` 100%, `applyImportTaskFields` 90%, `readImportInput` 82%, `parseImportSpec` 88%. `runImport`/`createImportParent`/`createImportTasks` covered only via e2e. |
| `cmd/deps.go` | ~80% | `outputDeps` 100%, `outputDepsTable` 100%, `outputDepsCompact` 100%. `runDeps` covered only via e2e. |
| `cmd/agent_name.go` (runAgentName) | 0% | 30-line function, uncovered |

### Test quality issues

| Finding | Location |
|---------|----------|
| Ineffectual assignments (4 instances) — value of `b` never used after `sendKey` | `internal/tui/create_test.go:294,726,772,815` |
| Dead `//nolint:gosec` directives (4 instances) — linter never fires on `int(f.Fd())` | `cmd/delete.go:87`, `cmd/skill.go:439`, `internal/filelock/filelock_unix.go:11,15` |
| Helper returns unused values (nolint:unparam) | Multiple locations across test files |

### Good
- Strong table-driven tests throughout internal packages
- Golden file snapshots for TUI (`TestSnapshot`)
- Concurrent lock testing in filelock
- E2E tests with `runKanban(t, ...)` helper
- TUI keypress simulation framework

### Recommendations
- Remove the 4 dead `//nolint:gosec` directives
- Fix the 4 ineffectual assignments — change to `_ = sendKey(...)`

---

## 3. Error Handling

**Score: 9/10 — Excellent**

- Structured error types with 20+ machine-readable error codes in `internal/clierr`
- Errors carry `Details map[string]any` for agent consumption
- `SilentError` for batch operations that already wrote output
- `loadConfig()` properly wraps migration errors
- `PersistentPreRun` handles skill staleness silently
- JSON error output format on `os.Stdout` for pipe-friendly usage

### Minor issues
- `defer unlock() //nolint:errcheck` — 3 instances where unlock errors are silently dropped (`cmd/create.go`, `cmd/import.go`, `cmd/edit.go`). Intentional (best-effort), but worth noting.

---

## 4. Dependency Management

**Score: 7/10 — Clean but risky**

### Dependencies (from go.mod)
| Dependency | Version | Risk |
|-----------|---------|------|
| `charm.land/bubbletea/v2` | v2.0.6 | **High** — pre-release vanity URL, not on standard Go module proxy yet |
| `charm.land/lipgloss/v2` | v2.0.3 | **High** — same, pre-release vanity URL |
| `charm.land/bubbles/v2` | v2.1.0 | **High** — same |
| `github.com/charmbracelet/glamour` | v1.0.0 | **Medium** — markdown rendering, heavy dependency tree |
| `github.com/fsnotify/fsnotify` | v1.10.1 | **Low** — mature, well-maintained |
| `github.com/spf13/cobra` | v1.10.2 | **Low** — standard |
| `go.yaml.in/yaml/v3` | v3.0.4 | **Low** — standard |

### Indirect dependency bloat
- 33 indirect dependencies pulled in by bubbles/bubbletea/lipgloss ecosystem
- glamour pulls in chroma, bluemonday, goldmark, etc.
- This is expected for a TUI app, but worth monitoring

### Recommendations
- Track `charm.land/*` stability — pin exact versions
- Consider whether glamour is needed for the entire app, or only for TUI detail view (it is)
- Run `go mod tidy` regularly

---

## 5. Documentation

**Score: 5/10 — README is thorough but incomplete**

### Documented in README
`init`, `create`, `list`, `show`, `edit`, `move`, `handoff`, `delete`, `archive`, `board`, `pick`, `agent-name`, `metrics`, `log`, `config`, `context`, TUI, global flags, config reference, shell completions, skills

### NOT documented in README
| Command | Reason |
|---------|--------|
| `import` | Complete omission — not in command list, no examples |
| `deps` | Complete omission — not in command list, no examples |
| `skill` (subcommands) | Only `skill install` mentioned in the skills section — `check`, `update`, `show` undocumented |
| `gitignore` | Internal command, maybe intentionally hidden |

### In-code documentation
- All exported symbols have doc comments
- Package-level docs in most `internal/` packages
- Some unexported functions lack comments (acceptable per Go conventions)

---

## 6. Performance & Memory

**Score: 8/10 — No major issues**

- Single binary, no runtime deps beyond filesystem
- TUI rendering is compute-bound on lipgloss (expected)
- File watcher uses debounce (100ms) — good
- `ReadAllLenient` reads all task files on every board command — this is the bottleneck for large boards
- No caching layer — `loadConfig()` runs on every command invocation

### Potential concerns
- Board with 1000+ tasks would reload all files on every `list`, `board`, `tui` refresh
- Config reloads on every command hit disk twice (find dir + read file)
- No benchmark tests

---

## 7. Security

**Score: 8/10 — Good for a CLI tool**

- No secrets handling
- `//nolint:gosec` on `int(os.Stdin.Fd())` — safe, gosec is over-zealous
- Config file at `0o600` for lock file — good
- No eval/exec of user input
- YAML parsing uses well-maintained library
- Input validation in import prevents ref injection attacks

---

## Additional Findings (Not in 7 Dimensions)

### Code Organization

**render.go (646 LOC) — Responsibilities:**
1. Column width calculation & column rendering
2. Card rendering (priority, tags, due date, age, claim)
3. Title word-wrapping (two variants: `wrapTitle` + `wrapTitle2`)
4. Detail view rendering
5. Markdown rendering (glamour integration)
6. Help screen
7. Move dialog + delete confirmation
8. Debug screen

**skill.go (619 LOC) — Dual responsibility:**
- Lines 18-293: Cobra command handlers for install/update/check/show
- Lines 295-427: Agent/skill resolution logic (domain logic)
- Lines 429-586: Full TUI bubbletea model (`selectModel`) for interactive multi-select
- Lines 588-619: Staleness checker called from PersistentPreRun

### Config Migration Chain (v1→v10)

- 9 migration functions, all registered in a map
- Some are no-ops (just version bumps): v1→v2, v6→v7, v9→v10
- No integration/end-to-end test for the full migration chain (only per-version compat tests)
- The `//nolint:unparam` annotations are justified — signature forced by map type

### Deps Now Tracks Parent/Child (Fixed 2026-07-09)

`internal/board/deps.go` now resolves both `depends_on` references AND parent/child links. `DepsOutput` includes `Parent` and `Children` fields, shown in table and compact output. Task A with parent B will correctly list B as parent in deps output.

### File Lock Is Advisory Only

`internal/filelock/filelock.go` uses `flock(LOCK_EX)` — advisory lock that works between processes but not enforced. Any process can ignore the lock. This is standard and fine for a CLI tool used by cooperative agents. The lock file path is derived from `resolveDir()`.

### Linter Config is Very Strict

38 linters enabled in `.golangci.yml` v2 format:
- `mnd` (magic numbers) — forces constants for numeric literals
- `funlen` (100 lines / 50 statements) — keeps functions small
- `gocyclo` (15) — prevents complex functions
- `revive` with 0 confidence — aggressive linting
- `gosec` — security scanning
- `nolintlint` with `require-explanation: true` and `allow-unused: false`

This is excellent for code quality. The `//nolint:mnd` annotations throughout are justified.

### Go Version

`go 1.25.7` in `go.mod` — very recent. OK since this is a standalone tool (not a library).

---

## "Looks Bad but Is Actually Fine"

| Concern | Reality |
|---------|---------|
| Pre-release `charm.land` vanity URLs | The bubbletea team controls charm.land. They moved to vanity URLs for v2. Well-maintained, just not on standard proxy. |
| 2.5x test code vs prod | Normal for Go CLI tools. Many tests are table-driven + golden file snapshots. Not bloat. |
| `defer unlock() //nolint:errcheck` | Best-effort unlock is standard practice. Closing the fd also releases the lock. |
| `wrapTitle` vs `wrapTitle2` duplication | The two functions have different width behaviors (first line vs rest). Minor dedup opportunity but not critical. |
| 38 linters | This is a feature, not a bug. Keeps code consistent and prevents regressions. |
| No CI/CD in this repo | GitHub Actions workflows exist but may not be visible locally. The README has CI badges. |
| `import.go`/`deps.go` had zero test coverage | Now have unit tests for core functions; integration paths covered by e2e. |

---

## Summary

| Dimension | Score | Priority for Action |
|-----------|-------|---------------------|
| Architecture & Coupling | 8/10 | Medium |
| Test Coverage & Quality | 7/10 | Medium |
| Error Handling | 9/10 | Low |
| Dependency Management | 7/10 | Medium |
| Documentation | 6/10 | Medium |
| Performance & Memory | 8/10 | Low |
| Security | 8/10 | Low |

### Top 5 Action Items

1. **Split `render.go`** (646 LOC) into domain-specific files — it's the new god file
2. **Extract `selectModel`** from `cmd/skill.go` into `internal/widget/` or `internal/tui/`
3. **Remove 4 dead `//nolint:gosec` directives** and fix 4 ineffectual test assignments
4. **Deduplicate `wrapTitle` / `wrapTitle2`** in render.go — nearly identical logic
5. **Add `--no-dry-run` flag** to import command for explicit opt-in to destructive mode

### Effort Estimates

| Item | Effort | Risk | Status |
|------|--------|------|--------|
| Test import.go | 2-3h | Low | ✅ Done |
| Test deps.go | 1-2h | Low | ✅ Done |
| Document import/deps | 30min | Low | ✅ Done |
| Split render.go | 2-3h | Medium (TUI golden files) | ❌ Pending |
| Extract selectModel | 1h | Low | ❌ Pending |
| Clean up nolint + assignments | 15min | Low | ❌ Pending |
| Add LockWithTimeout to filelock | 30min | Low | ✅ Done |
| Color validation for age threshold ANSI codes | 15min | Low | ✅ Done |
| Parent/child tracking in deps | 1h | Low | ✅ Done |
| --dry-run flag, body_file, class/due/estimate for import | 1-2h | Low | ✅ Done |
| Deduplicate wrapTitle/wrapTitle2 | 30min | Low | ❌ Pending |
