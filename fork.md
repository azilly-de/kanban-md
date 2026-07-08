# Fork Differences: azilly-de/kanban-md vs antopolskiy/kanban-md

This document describes the differences between our fork and the upstream
repository, and what to watch out for when pulling changes upstream.

## Biggest Differences

### 1. Charm v2 Upgrade (Pervasive)

The most consequential change: we upgraded all three Bubble Tea ecosystem
packages from `github.com/charmbracelet` v1 to `charm.land` v2 vanity URLs.

| Package | Upstream (v1) | Our Fork (v2) |
|---------|---------------|---------------|
| bubbletea | `github.com/charmbracelet/bubbletea v1.3.10` | `charm.land/bubbletea/v2 v2.0.6` |
| bubbles | `github.com/charmbracelet/bubbles v0.21.1` | `charm.land/bubbles/v2 v2.1.0` |
| lipgloss | `github.com/charmbracelet/lipgloss v1.1.1` (indirect) | `charm.land/lipgloss/v2 v2.0.3` (direct) |

This touches **28 files** across `go.mod`, all `internal/tui/`, `internal/output/`,
`cmd/tui.go`, `cmd/tui-showcase/main.go`, `cmd/skill.go`, and all TUI test files.

**API differences to expect during merge:**

- `View() string` → `View() tea.View` (returns `tea.NewView(content)`, sets
  `v.AltScreen = true`)
- `tea.KeyMsg` → `tea.KeyPressMsg` in tests (different structs, see below)
- Key constants moved: `tea.KeyCtrlC` replaced by
  `tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}`
- `lipgloss.SetColorProfile()` removed — v2 auto-detects
- `tea.NewProgram(model, tea.WithAltScreen())` → `tea.NewProgram(model)`
  (alt-screen is set inside `View()`)

### 2. TUI Board Split (Structural)

Upstream has a single monolithic `internal/tui/board.go` (~2100 lines).

We split it into 5 files:

| File | Purpose |
|------|---------|
| `board.go` | Core model, Init/Update/View, loadTasks, mutation executors |
| `keys.go` | All key handlers, navigation, search input |
| `render.go` | All rendering: board, detail, dialogs, cards, status bar |
| `scroll.go` | Scroll logic: chromeHeight, visibleCards, ensureVisible, clamp |
| `style.go` | Styles, view enum, layout constants, age colors |
| `wizard.go` | Create/edit wizard: handleCreateKey, executeCreate/Edit, step views |

### 3. New Commands (Not in Upstream)

- **`kanban-md deps <ID>`** — dependency-aware queries (`--upstream`,
  `--downstream`, `--transitive`). Backed by `internal/board/deps.go`.
- **`kanban-md import [FILE]`** — bulk task import from JSON/YAML with
  dependency wiring and ref-to-ID mapping. Backed by `internal/task/file.go` helpers.

### 4. Task Frontmatter Extensions

Our `Task` struct has additional fields not present upstream:

- `Branch string` — git branch associated with the task
- `Worktree string` — worktree path associated with the task

These are `omitempty` so they serialise compatibly.

Backed by CLI flags: `edit --branch`, `edit --clear-branch`, `edit --worktree`,
`edit --clear-worktree`, `show --children` (shows parent + children status).

### 5. Body Sections

The `--section` flag extracts named sections from task bodies
(`internal/task/section.go`). A section is any `## Title` heading and its
following content. Flags: `show --section NAME`, `edit --set-section NAME
--section-body "..."`.

### 6. Token-Efficient Output

`show --prompt` renders tasks in a compact, token-efficient format suited for
LLM consumption. Configurable fields via `--fields`. Backed by
`internal/output/prompt.go`.

### 7. TUI-Specific Enhancements (Not in Upstream)

- **Multiline body editing** — `Enter` inserts a newline in the body textarea;
  `Ctrl+Enter` (or `Ctrl+J`/`Ctrl+M`) submits from any wizard step.
- **Narrow terminal panic fix** — bounds-check prevents `slice bounds out of
  range` on very narrow terminals.
- **Defense-in-depth NextID scan** — `task.MaxIDFromFiles()` scans all task
  files for the actual max ID before creating, preventing ID collisions after
  crashes or concurrent TUI creates.

### 8. Config Compact Test

Added `internal/config/testdata/compat/v10/config.yml` with TUI age
thresholds and hide-empty-columns settings.

---

## What Has Precedence Over Upstream

When merging upstream changes, the following **always** take precedence (do NOT
accept upstream's version):

| Precedence | What | Why |
|------------|------|-----|
| **Absolute** | `charm.land/*/v2` imports | v1 → v2 is a breaking upgrade; reverting would require rewriting all 28 files |
| **Absolute** | Board struct + split files | Our `board.go` is much smaller and delegates to `keys.go`, `render.go`, `scroll.go`, `style.go`, `wizard.go` |
| **Absolute** | `tea.View()` return type + `tea.NewView()` | v2 API requirement |
| **Absolute** | `tea.KeyPressMsg` usage in tests | v2 API requirement |
| **Absolute** | `tea.NewProgram(model)` (no `WithAltScreen`) | v2 API requirement |
| **High** | Our `executeCreate`/`executeEdit`/`executeMove`/`executeDelete` | These delegate to `board.*` mutation layer |
| **High** | Our `handleBoardKey` | Already has sort/search keys + `handleBoardActionKey` extraction |
| **High** | Our `renderStatusBar` | Shows sort/filter indicators instead of full key list |
| **High** | Multiline body support (Ctrl+Enter) | Would regress if reverted |
| **High** | NextID defense-in-depth | Safety against ID collision |
| **High** | Narrow terminal bounds check | Prevents panic |
| **High** | Our `Task` struct (has Branch/Worktree) | Adding fields is safe (`omitempty`); removing them is not |
| **Medium** | New CLI flags (`--parent`, `--branch`, `--section`, etc.) | Removing flags breaks downstream usage |
| **Medium** | Our `AGENTS.md` (restructured, concise) | Style preference, not critical |
| **Low** | Comment removal in `internal/board/mutate.go` | Cosmetic; accept upstream comments if they add value |

---

## Merge Strategy

### per-commit

When cherry-picking individual upstream commits:

1. **Check imports first** — if the commit adds new imports of
   `github.com/charmbracelet/*`, convert to `charm.land/*/v2`.
2. **Check for `internal/tui/board.go` changes** — if the commit touches
   board.go, look at which function(s) changed and apply that logic to our
   split files:
   - Key handlers → `keys.go`
   - Rendering → `render.go`
   - Layout/scroll → `scroll.go`
   - Styles/constants → `style.go`
   - Wizards (create/edit) → `wizard.go`
   - Core model/mutations → `board.go`
3. **Check for `View()` changes** — if the commit changes `View() string`,
   adapt to `View() tea.View` wrapping with `tea.NewView()`.
4. **Check test changes** — adapt `tea.KeyMsg` to `tea.KeyPressMsg` and
   `.Content` field access on view output.

### manual

When manually applying upstream changes:

1. **Run `make test-unit && make build && make lint`** after any merge to
   catch v2 API mismatches.
2. **Golden file tests** — after adapting rendering changes, run
   `go test ./internal/tui/ -run TestSnapshot -update` to regenerate.
3. **E2E tests** always run against our fork's unique test fixtures — if
   upstream deletes/changes a fixture we depend on, update ours.

### Conflict Categories

| Conflict | Resolution |
|----------|------------|
| Import path conflict | Always use `charm.land/*/v2` |
| `board.go` line collision | Apply upstream logic to our split structure |
| New TUI feature that doesn't exist in our fork | Implement in correct split file |
| New test | Adapt to v2 test patterns |
| Config field changes | Apply upstream migration logic, add our compat fixture |
| CI/workflow changes | Usually safe to accept as-is |
| README/docs | Prefer our version for unique features; merge upstream additions |
