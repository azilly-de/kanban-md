# Tech Debt Audit: kanban-md

> Generated: 2026-06-14 (updated 2026-07-10, repeat-run)
> Scope: Full repository audit
> Total: 11,481 LOC prod / 28,158 LOC test / 2.5x test:prod ratio

---

## Architecture & Coupling

**Score: 7/10 — Down 1 from prior audit — new duplication surfaced**

### Strengths
- Clean package layering: `cmd/` → `internal/{board,config,task,output,tui,...}`. No circular dependencies.
- `internal/clierr` provides structured error types with machine-readable codes.
- `internal/board/mutate.go` now centralizes Create/Edit/Move/Delete/PickAndClaim — good extraction.
- File lock + watcher are cleanly separated into their own packages.

### Issues

| Severity | Finding | Location | Status |
|----------|---------|----------|--------|
| High | `render.go` is still a god file (673 LOC, 8 responsibilities) | `internal/tui/render.go` | UNRESOLVED (grew from 646) |
| **High** | **NEW: `cmd/move.go` has ~90 LOC of dead-duplicate WIP enforcement — logic identical to `internal/board/mutate.go:129-195`. Only called by `handoff.go`, which should also use `board.Move`.** | `cmd/move.go:137-226` | **NEW** |
| **High** | **NEW: `handoff.go` bypasses the shared mutation layer entirely — manual find/read/WIP-check/move/write/log instead of `board.Move`. This is the last command not using the shared layer.** | `cmd/handoff.go:79-173` | **NEW** |
| Medium | `skill.go` embeds a full TUI `selectModel` in a cobra command file (618 LOC) | `cmd/skill.go:490-576` | UNRESOLVED |
| Medium | `edit.go` at 492 LOC with 25+ flags is a monolithic command | `cmd/edit.go` | UNRESOLVED |
| Low | `render.go` `wrapTitle` and `wrapTitle2` are nearly identical | `internal/tui/render.go:231-320` | UNRESOLVED |
| Low | `cmd/root.go:166-201` has 5 thin wrapper functions (`checkWIPLimit`, `logActivity`, `checkClaim`, `validateDeps`, `parseIDs`) that just delegate to `board.*`/`task.*`. Convenient for within-package callers but adds indirection. | `cmd/root.go:166-201` | NEW |

### Repeat-run delta
- Prior finding: "Duplicated WIP logic between cmds and board layer" — was flagged as general concern. Now concretely measurable: `cmd/move.go` has 4 functions (80 LOC) that are direct copies of `internal/board/mutate.go`. And `handoff.go` does its own raw mutation.

---

## Test Coverage & Quality

**Score: 7/10 — Unchanged**

### Coverage: ~93% statements
`go tool cover` shows no functions at 0% — the prior gaps (cmd/import.go helpers now tested, cmd/deps.go helpers now tested) appear filled.

### Prior findings

| Finding | Location | Status |
|---------|----------|--------|
| Ineffectual assignments (4 instances) — value of `b` never used after `sendKey` | `internal/tui/create_test.go:294,726,772,815` | **UNRESOLVED** |
| `staticcheck` SA4006 confirms these are still live | same lines | UNRESOLVED |
| Dead `//nolint:gosec` directives (4 instances) | `cmd/delete.go:87`, `cmd/skill.go:439`, `internal/filelock/filelock_unix.go:11,15` | **RESOLVED** — no longer present; only legitimate `nolint:gosec` comments remain |

### NEW findings

| Severity | Finding | Location |
|----------|---------|----------|
| Low | e2e TUI tests use `time.Sleep(80ms)` for synchronization — fragile, slow, flaky on CI | `e2e/tui_harness_test.go:140,183,276`; `e2e/tui_action_shortcuts_test.go:36,246`; `e2e/tui_create_edit_test.go:105` |
| Low | e2e has 336 test functions across 17 files (947 lines in claim_test.go alone). E2e tests use real filesystem and spawn the binary — fast for a CLI tool but slowest part of the test suite. | `e2e/*.go` |

### Good
- Strong table-driven tests throughout internal packages
- Golden file snapshots for TUI (`TestSnapshot`)
- Concurrent lock testing in filelock
- E2e tests with `runKanban(t, ...)` helper
- TUI keypress simulation framework
- No functions at 0% coverage anymore

---

## Error Handling

**Score: 9/10 — Unchanged**

- Structured error types with 20+ machine-readable error codes in `internal/clierr`
- Errors carry `Details map[string]any` for agent consumption
- `SilentError` for batch operations that already wrote output
- `PersistentPreRun` handles skill staleness silently
- JSON error output format on `os.Stdout`

### Minor issues
- `defer unlock() //nolint:errcheck` — 3 instances where unlock errors are silently dropped. Intentional (best-effort), but worth noting.

---

## Dependency Management

**Score: 7/10 — Unchanged**

### Risk profile (from go.mod)

| Dependency | Version | Risk |
|-----------|---------|------|
| `charm.land/bubbletea/v2` | v2.0.6 | High — pre-release vanity URL |
| `charm.land/lipgloss/v2` | v2.0.3 | High — same |
| `charm.land/bubbles/v2` | v2.1.0 | High — same |
| `github.com/charmbracelet/glamour` | v1.0.0 | Medium — heavy dep tree |
| `github.com/fsnotify/fsnotify` | v1.10.1 | Low |
| `github.com/spf13/cobra` | v1.10.2 | Low |
| `go.yaml.in/yaml/v3` | v3.0.4 | Low |

### Indirect dependency bloat
- 33 indirect deps from bubbles/bubbletea/lipgloss ecosystem
- glamour pulls in chroma, bluemonday, goldmark, etc.
- This is expected for a TUI app

---

## Documentation

**Score: 6/10 — Improved from prior 5/10**

### Prior findings

| Finding | Status |
|---------|--------|
| `import` command undocumented in README | **RESOLVED** — now documented (README:382-392) |
| `deps` command undocumented in README | **RESOLVED** — now documented (README:365-380) |
| `skill` subcommands `check`, `update`, `show` undocumented | **UNRESOLVED** — only `install` has docs in README |

### NEW findings

| Severity | Finding | Location |
|----------|---------|----------|
| Low | `fork.md` has stale API reference: says `View() string → View() tea.View` at line 25, but `View()` no longer returns `string` — it already returns `tea.View`. Also says "this is what changed during merge" but the fork already stabilized on v2. The doc reads like a merge memo, not a reference. | `fork.md:24-28` |
| Low | `AGENTS.md` (134 lines) and `.claude/skills/kanban-based-development/SKILL.md` both describe overlapping workflows — pick/claim/release/merge. The SKILL.md is 3x the size and the canonical agent instruction; AGENTS.md just references it. This duplication could drift. | `AGENTS.md:91-134` vs `SKILL.md` |

---

## Performance & Memory

**Score: 7/10 — Down 1 from prior audit — new N+1 read finding**

### Prior findings (still valid)
- Single binary, no runtime deps beyond filesystem
- TUI rendering is compute-bound on lipgloss (expected)
- File watcher uses debounce (100ms) — good
- No caching layer — `loadConfig()` runs on every command invocation
- Board with 1000+ tasks would reload all files on every command
- No benchmark tests

### NEW findings

| Severity | Finding | Location |
|----------|---------|----------|
| Medium | WIP enforcement reads all tasks 3x per check. `enforceClassWIP` calls `task.ReadAllLenient` up to 3 times: once for class count, once after bypass check for column count. `enforceMoveWIP` calls it a 4th time if no class. All three paths should accept a pre-read `[]*task.Task`. | `internal/board/mutate.go:135,148,162` |

---

## Security

**Score: 8/10 — Unchanged**

- No secrets handling
- `//nolint:gosec` on `int(os.Stdin.Fd())` — safe, over-zealous
- Config file at `0o600` for lock file — good
- No eval/exec of user input
- YAML parsing uses well-maintained library
- Input validation in import prevents ref injection attacks

---

## Top 5 "If you fix nothing else, fix these"

### 1. REFACTOR: Migrate `handoff.go` to `board.Move` [NEW — Critical path]
`cmd/handoff.go:79-173` does manual find/read/claim-check/WIP-check/move/write/log instead of calling `board.Move`. This is the **last command** that bypasses the shared mutation layer. It also prevents removing the stale WIP enforcement in `cmd/move.go`.

**Fix sketch:**
```go
func executeHandoff(cfg *config.Config, id int, cmd *cobra.Command) (*task.Task, error) {
    claimant, _ := cmd.Flags().GetString("claim")
    release, _ := cmd.Flags().GetBool("release")
    blockReason, _ := cmd.Flags().GetString("block")
    note, _ := cmd.Flags().GetString("note")
    addTimestamp, _ := cmd.Flags().GetBool("timestamp")

    // Use existing handoff logic for review status validation,
    // then delegate the move to board.Move.
    result, err := board.Move(cfg, board.MoveParams{
        ID:        id,
        NewStatus: "review",
        Claimant:  claimant,
        SetClaim:  true,  // or false if --release
    }, time.Now())
    if err != nil {
        return nil, err
    }
    t := result.Task
    // Apply handoff-specific mutations (note, block, release) via
    // board.Edit with an applyFn.
    ...
}
```

**Effort:** M (2-3h). **Impact:** Removes ~90 LOC of dead duplicate WIP code.

### 2. REFACTOR: Delete dead WIP enforcement from `cmd/move.go` [NEW — High]
After #1, `cmd/move.go:137-226` (`enforceMoveWIP`, `enforceWIPLimit`, `enforceWIPLimitForClass`, `countByClass`) and `cmd/root.go:168` (`checkWIPLimit`) become unreachable dead code. Delete them.

**Effort:** S (15min). **Risk:** Low — `grep`-verify no callers remain.

### 3. SPLIT: `render.go` (673 LOC)
Unchanged from prior audit. Render layer has 8 responsibilities.

**Effort:** M (2-3h). **Risk:** Medium — golden files must be updated.

### 4. EXTRACT: `selectModel` from `cmd/skill.go`
TUI component embedded in a CLI command file.

**Effort:** S (1h). **Risk:** Low.

### 5. DEDUP: `wrapTitle` / `wrapTitle2`
Nearly identical width logic. `wrapTitle2` has first-line vs rest-line width; `wrapTitle` is single-width. Can be unified with a config struct or a `firstWidth, restWidth` signature.

**Effort:** S (30min). **Risk:** Low — golden files may change.

---

## Quick wins

- [ ] **FIX:** Remove 4 dead `//nolint:gosec` directives (**RESOLVED** — already clean)
- [ ] **FIX:** Fix 4 ineffectual assignments in `internal/tui/create_test.go` — change to `_ = sendKey(...)`
- [ ] **CLEAN:** Delete `cmd/move.go:137-226` after migrating handoff (top-1 dependent)
- [ ] **DOC:** Update `fork.md` to reflect reality (no longer a fork in active merge, more of a maintenance document)
- [ ] **DOC:** Document `skill check`, `skill update`, `skill show` in README

---

## Things that look bad but are actually fine

| Concern | Reality |
|---------|---------|
| Pre-release `charm.land` vanity URLs | The bubbletea team controls charm.land. Well-maintained, just not on standard proxy. |
| 2.5x test code vs prod | Normal for Go CLI. Many tests are table-driven + golden files. |
| `defer unlock() //nolint:errcheck` | Best-effort unlock is standard; closing the fd releases the lock. |
| `wrapTitle` vs `wrapTitle2` duplication | Different width behaviors (first line vs rest). Minor dedup opportunity. |
| 38 linters | Feature, not bug — keeps code consistent. |
| `checkWIPLimit` / `logActivity` / `checkClaim` thin wrappers in `cmd/root.go` | Convenience shorthands within the `cmd` package. Acceptable pattern. |
| No CI/CD visible locally | GitHub Actions workflows exist. README shows badges. |
| `import.go` and `deps.go` are new commands | They now have unit tests for core functions; integration covered by e2e. |
| `cmd/move.go` and `internal/board/mutate.go` both have `enforceMoveWIP` | These are in different packages and currently both used. **But** after handoff migration, the `cmd` versions become dead code. This is the one case where this section overlaps with actual findings — flagged so it's transparent. |

---

## Open questions for the maintainer

1. **handoff migration priority?** — `handoff.go` is the last command not using `board.*`. Is there a design reason it was kept manual (e.g., need atomic block+move+release in one transaction)? If so, `board` could gain a `Handoff` function.

2. **fork.md purpose?** — Is this a living reference document or a one-time merge artifact? It currently reads as both. If the fork is stable (not actively merging upstream), the doc could be deprecated or shrunk to a changelog.

3. **Archived task subdirectory?** — `ideas.md` proposes moving archived tasks to `tasks/archive/`. This would be the largest performance improvement for large boards. Is it on the roadmap?

4. **e2e / unit boundary?** — 336 e2e test functions. Some internal-package unit tests could move to e2e (and vice versa). Is there a preferred boundary?

---

## Effort summary

| Item | Effort | Risk | Status |
|------|--------|------|--------|
| Migrate handoff -> board.Move | M (2-3h) | Low | ❌ Pending |
| Delete dead WIP in cmd/move.go | S (15min) | Low | ❌ Pending |
| Split render.go | M (2-3h) | Medium | ❌ Pending |
| Extract selectModel from skill.go | S (1h) | Low | ❌ Pending |
| Fix 4 ineffectual test assignments | S (5min) | Low | ❌ Pending |
| Dedup wrapTitle/wrapTitle2 | S (30min) | Low | ❌ Pending |
| Document skill subcommands | S (15min) | Low | ❌ Pending |
| Add N+1 read fix for WIP checks | S (30min) | Low | ❌ Pending |
