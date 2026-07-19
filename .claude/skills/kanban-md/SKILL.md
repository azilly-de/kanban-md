---
name: kanban-md
description: >
  Manage kanban boards from the CLI. Use for task operations, project
  tracking (backlog, sprint, priorities, blockers), or board workflows
  (standup, triage, sprint planning, metrics).
allowed-tools:
  - Bash(kanban-md *)
  - Bash(kbmd *)
---
<!-- kanban-md-skill-version: 0.31.0 -->

# kanban-md

Manage kanban boards stored as Markdown files with YAML frontmatter.
Each task is a `.md` file in `kanban/tasks/`. The CLI is `kanban-md`
(alias `kbmd` if installed via Homebrew).

Be **token-frugal**: `--compact` for scanning lists; default format for
reading task details; `--json` only when piping to another tool.

## Current Board State

!`kanban-md board 2>/dev/null || echo 'No board found — run: kanban-md init --name PROJECT_NAME'`

## Rules

- Use `--compact` for listing commands (`list`, `board`, `metrics`, `log`) to get
  token-efficient one-line output.
- Use `kanban-md show ID` (default table format) to read task details — it includes
  the full body and all fields in a human-readable layout. Only add `--json` when you
  need to pipe the output to another tool or parse fields programmatically.
- Always pass `--yes` when deleting (`kanban-md delete ID --yes`).
- Dates use `YYYY-MM-DD` format.
- Statuses and priorities are board-specific. Check the board state above or run
  `kanban-md board` to discover valid values before using them.
- Default statuses: backlog, todo, in-progress, review, done.
- Default priorities: low, medium, high, critical.
- Use `pick --claim <agent> --status todo --move in-progress` instead of list → edit → move — it is atomic and prevents claim races.
- Use `-a` / `--append-body` with `--claim <agent>` for progress notes — it appends without overwriting and renews the claim.
- Check the current status before calling `--next` or `--prev` — they fail at boundary statuses.
- Pass only one of `--status`, `--next`, or `--prev` to `move`.
- Quote titles with special characters: `kanban-md create "Fix: the 'login' bug"`.

## Decision Tree

| User wants to...                        | Command                                                          |
|-----------------------------------------|------------------------------------------------------------------|
| See board overview / standup            | `kanban-md board --compact`                                      |
| Get a unique agent name (for claims)    | `kanban-md agent-name`                                           |
| List all tasks                          | `kanban-md list --compact`                                       |
| List tasks by status                    | `kanban-md list --compact --status todo,in-progress`             |
| List tasks by priority                  | `kanban-md list --compact --priority high,critical`              |
| List tasks by assignee                  | `kanban-md list --compact --assignee alice`                      |
| List tasks by tag                       | `kanban-md list --compact --tag bug`                             |
| List blocked tasks                      | `kanban-md list --compact --blocked`                             |
| List ready-to-start tasks               | `kanban-md list --compact --not-blocked --status todo`           |
| List tasks with resolved deps           | `kanban-md list --compact --unblocked`                           |
| Find a specific task                    | `kanban-md show ID`                                              |
| Claim next available task               | `kanban-md pick --claim <agent> --status todo --move in-progress`|
| Create a task                           | `kanban-md create "TITLE" --priority P --tags T`                 |
| Create a task with body                 | `kanban-md create "TITLE" --body "DESC"`                         |
| Create and immediately claim a task     | `kanban-md create "TITLE" --priority P --claim <agent>`          |
| Start working on a task                 | `kanban-md move ID in-progress`                                  |
| Advance to next status                  | `kanban-md move ID --next`                                       |
| Move a task back                        | `kanban-md move ID --prev`                                       |
| Complete a task                         | `kanban-md move ID done`                                         |
| Edit task fields                        | `kanban-md edit ID --title "NEW" --priority P`                   |
| Add/remove tags                         | `kanban-md edit ID --add-tag T --remove-tag T`                   |
| Set a due date                          | `kanban-md edit ID --due 2026-03-01`                             |
| Block a task                            | `kanban-md edit ID --block "REASON"`                             |
| Unblock a task                          | `kanban-md edit ID --unblock`                                    |
| Add a dependency                        | `kanban-md edit ID --add-dep DEP_ID`                             |
| Set a parent task                       | `kanban-md edit ID --parent PARENT_ID`                           |
| Append a note to task body              | `kanban-md edit ID --append-body "note" --timestamp`             |
| Hand off a task to review               | `kanban-md handoff ID --claim <agent> --note "…" --release`      |
| Delete a task                           | `kanban-md delete ID --yes`                                      |
| See flow metrics                        | `kanban-md metrics --compact`                                    |
| See activity log                        | `kanban-md log --compact --limit 20`                             |
| See recent activity for a task          | `kanban-md log --compact --task ID`                              |
| See dependencies for a task             | `kanban-md deps ID`                                              |
| Show both upstream and downstream deps  | `kanban-md deps ID --upstream --downstream --transitive`         |
| Archive a task (soft-delete)            | `kanban-md archive ID`                                           |
| Configure the board                     | `kanban-md config`                                               |
| Set a config value                      | `kanban-md config set KEY VALUE`                                 |
| Get a config value                      | `kanban-md config get KEY`                                       |
| Open the interactive board UI           | `kanban-md tui`                                                  |
| Bulk-create tasks from a file           | `kanban-md import FILE`                                          |
| Bulk-create tasks (dry-run)             | `kanban-md import FILE --dry-run`                                |
| Install agent skills                    | `kanban-md skill install`                                        |
| Check installed skill versions          | `kanban-md skill check`                                          |
| Generate shell completion script        | `kanban-md completion bash`                                      |
| Get a board context summary             | `kanban-md context`                                              |
| Initialize a new board                  | `kanban-md init --name "NAME"`                                   |

## Core Commands

### list (alias: ls)

```bash
kanban-md list [--status S] [--priority P] [--assignee A] [--tag T] \
  [--sort FIELD] [-r] [-n LIMIT] [--blocked] [--not-blocked] \
  [--parent ID] [--unblocked] [--unclaimed] [--claimed-by AGENT] \
  [--class CLASS] [--search TERM] [--archived] [--group-by FIELD]
```

Sort fields: id, title, status, priority, created, updated, due. `-r` reverses.
`--unblocked` shows tasks whose dependencies are all at terminal status.
`--search` searches title, body, and tags (case-insensitive).
`--group-by` groups results by a field. `--archived` shows only archived tasks.

### create (alias: add)

```bash
kanban-md create "TITLE" [--status S] [--priority P] [--assignee A] \
  [--tags T1,T2] [--due YYYY-MM-DD] [--estimate E] [--body "TEXT"] \
  [--parent ID] [--depends-on ID1,ID2] [--claim AGENT] [--class CLASS]
```

Title can be a positional argument or `--title "TITLE"`. `--description` is
an alias for `--body`. `--tag` is an alias for `--tags`.
Prints the created task ID and summary. `--claim` immediately claims the
task for an agent, combining creation and claiming in one step.

### show

```bash
kanban-md show ID[,ID,...] [--prompt] [--section NAME] [--fields FIELDS] \
  [--children]
```

Default format shows all fields including the body in a readable layout.
Multi-ID is supported with `--prompt` mode.
`--prompt` produces token-efficient output for LLM contexts.
`--fields` narrows prompt output (comma-separated: title,status,tags,body).
`--section` extracts a named section from the task body.
`--children` shows the parent task with a status summary of its children.
For the JSON schema, see [references/json-schemas.md](references/json-schemas.md).

### agent-name

```bash
kanban-md agent-name
```

Generates a random two-word identifier (e.g. `frost-maple`) to use as a claim name.
Run once per agent session and remember the result.

### edit

```bash
kanban-md edit ID[,ID,...] [--title T] [--status S] [--priority P] \
  [--assignee A] [--class CLASS] [--add-tag T] [--remove-tag T] \
  [--due YYYY-MM-DD] [--clear-due] [--estimate E] \
  [--body "TEXT"] [-a "TEXT"] [--set-section NAME] [--section-body "TEXT"] \
  [--started YYYY-MM-DD] [--clear-started] \
  [--completed YYYY-MM-DD] [--clear-completed] \
  [--parent ID] [--clear-parent] [--add-dep ID] [--remove-dep ID] \
  [--branch NAME] [--clear-branch] [--worktree PATH] [--clear-worktree] \
  [--block "REASON"] [--unblock] \
  [--claim AGENT] [--release] [-t]
```

Only specified fields are changed. Prints a confirmation message.
`-a` / `--append-body` appends text without replacing the existing body.
`-t` / `--timestamp` prefixes a timestamp line when appending.
`--set-section` creates or replaces a named section in the body (use with `--section-body`).
`--class` sets the class of service.
`--branch` / `--worktree` track git branch and worktree path on the task.
`--claim` claims (or renews) the task for the agent.
`--release` releases the claim.
Accepts comma-separated IDs for bulk edits.

### move

```bash
kanban-md move ID[,ID,...] STATUS
kanban-md move ID --next [--claim AGENT]
kanban-md move ID --prev [--claim AGENT]
kanban-md move ID STATUS --claim AGENT
```

Auto-sets Started on first move from initial status. Auto-sets Completed on move to terminal status.
Accepts comma-separated IDs for bulk moves. `--claim` claims the task during the move (useful when
resuming a parked task). Warns about lingering worktree/branch when moving to terminal status.

### pick

```bash
kanban-md pick --claim AGENT [--status S] [--move STATUS] [--tags T1,T2] [--no-body]
```

Atomically finds the highest-priority unclaimed, unblocked task and claims it.
`--status` restricts which column to pick from. `--move` moves the task to a new status.
`--tags` filters by tags (OR logic). `--no-body` suppresses full task output.
Warns if the picked task has an existing worktree or branch from a previous claim.

### handoff

```bash
kanban-md handoff ID[,ID,...] --claim AGENT [--note "TEXT"] [--block "REASON"] [--release] [-t]
```

Moves the task to `review`, appends a handoff note, and optionally marks it blocked and/or releases
the claim. Use when parking work for another agent or waiting on user input. `-t` adds a timestamp.
Accepts comma-separated IDs for batch handoffs.

### context

```bash
kanban-md context [--sections in-progress,blocked,overdue,recently-completed] \
  [--days N] [--write-to FILE]
```

Generates a markdown board summary suitable for embedding in `CLAUDE.md` or `AGENTS.md`.
`--write-to` writes (or updates) the summary inside a delimited block in the target file.
`--days` controls the recently-completed lookback window (default: 7).

### delete (alias: rm)

```bash
kanban-md delete ID[,ID,...] [--yes] [-y]
```

Always pass `--yes` or `-y` (non-interactive context requires it).
Soft-deletes by moving to archived status. Warns if other tasks depend on
the deleted task. Batch delete requires `--yes`.

### board (alias: summary)

```bash
kanban-md board [--watch] [--group-by FIELD] [--parent ID]
```

Shows board overview: task counts per status, WIP utilization,
blocked/overdue counts, priority distribution.
`--watch` / `-w` live-updates the board on file changes (Ctrl+C to stop).
`--group-by` groups the board by a field (class, assignee, etc.).
`--parent` filters the board to children of a specific parent task.

### metrics

```bash
kanban-md metrics [--since YYYY-MM-DD] [--parent ID]
```

Shows throughput (7d/30d), avg lead/cycle time, flow efficiency,
aging items. `--parent` scopes metrics to children of a task.

### log

```bash
kanban-md log [--since YYYY-MM-DD] [--limit N] [--action TYPE] [--task ID]
```

Action types: create, move, edit, delete, block, unblock, handoff, release.

### Global Flags

All commands accept: `--json`, `--table`, `--compact` (alias `--oneline`), `--dir PATH`, `--no-color`.

### deps

```bash
kanban-md deps ID [--upstream] [--downstream] [--transitive]
```

Shows upstream (what this task depends on) and downstream (what depends on
this task) dependencies. `--transitive` follows the full chain. Shows parent
and children.

### config

```bash
kanban-md config          # show all config values
kanban-md config get KEY  # get a single value
kanban-md config set KEY VALUE  # set a writable value
```

View or modify board configuration. Writable keys: `board.name`,
`board.description`, `defaults.status`, `defaults.priority`,
`defaults.class`, `claim_timeout`, `tui.title_lines`,
`tui.hide_empty_columns`.

### init

```bash
kanban-md init --name "NAME" [--statuses S1,S2,...] [--wip-limit status:N] [--gitignore auto|yes|no]
```

`--statuses` sets custom status columns. `--wip-limit` sets WIP limits
per status (repeatable, format: `status:N`). `--gitignore` controls whether
`kanban/` is added to `.gitignore`: `auto` (default, add only if in a git
repo), `yes` (always add), `no` (skip).

### tui

```bash
kanban-md tui [--hide-empty-columns] [--show-empty-columns]
```

Launches the interactive terminal UI with live-reload on file changes.
Navigate with arrow keys or vim-style h/j/k/l, press `?` for help.

### import

```bash
kanban-md import [FILE] [--dry-run]
```

Bulk-creates tasks from a JSON or YAML spec. Tasks can reference each
other via local refs; dependencies are wired automatically. Use `-` for
stdin. `--dry-run` validates without creating.

### completion

```bash
kanban-md completion bash|zsh|fish|powershell
```

Generates a shell completion script for the given shell.

### skill

```bash
kanban-md skill install [--agent claude,codex,...] [--skill kanban-md,...] [--force] [--global] [--path DIR]
kanban-md skill update [--agent ...]
kanban-md skill check [--agent ...]
kanban-md skill show --skill NAME
```

Manages embedded agent skills for AI coding assistants. `skill install`
copies skills to the agent's skill directory. `skill update` refreshes
outdated skills. `skill check` compares installed versions.

## Workflows

### Daily Standup

1. `kanban-md board --compact` — board overview
2. `kanban-md list --compact --status in-progress` — in-flight work
3. `kanban-md list --compact --blocked` — stuck items
4. `kanban-md metrics --compact` — throughput and aging
5. Summarize: completed, active, blocked, aging items

Done when you have a board overview, current in-flight list, blocked list, and metrics summary.

### Triage New Work

1. `kanban-md list --compact --status backlog --sort priority -r` — review backlog
2. For items to promote: `kanban-md move ID todo`
3. For new items: `kanban-md create "TITLE" --priority P --tags T`
4. For stale items: `kanban-md delete ID --yes`

Done when backlog is reviewed and every item is promoted, created, or deleted.

### Sprint Planning

1. `kanban-md board --compact` — current state
2. `kanban-md list --compact --status backlog,todo --sort priority -r` — candidates
3. Promote selected: `kanban-md move ID todo`
4. Assign: `kanban-md edit ID --assignee NAME`
5. Set deadlines: `kanban-md edit ID --due YYYY-MM-DD`

Done when all promoted items have an assignee and due date.

### Complete a Task

1. `kanban-md move ID done` — marks complete, sets Completed timestamp
2. `kanban-md show ID` — verify status and timestamps

Done when the task appears in `done` on the board.

### Track a Bug

1. `kanban-md create "Fix: DESCRIPTION" --priority high --tags bug`
2. `kanban-md edit ID --body "Steps to reproduce: ..."`

Done when the bug task is in the backlog with reproduction steps.

### Track a Dependency Chain

1. Create parent: `kanban-md create "Epic title"`
2. Create subtask: `kanban-md create "Subtask" --parent PARENT_ID`
3. Or add dependency: `kanban-md create "Task B" --depends-on TASK_A_ID`
4. List unresolved: `kanban-md list --compact --blocked`

Done when parent and child tasks exist and dependencies are visible in the blocked list.

## Agent Task Lifecycle

Combination commands that minimize round-trips. Replace `<agent>` with your `agent-name`.

### Session start

```bash
kanban-md agent-name               # generate a unique claim name; remember it
kanban-md board --compact          # orient: what's active, blocked, overdue
```

Done when you have an agent identity and know the board state.

### Pick and claim

```bash
kanban-md pick --claim <agent> --status todo --move in-progress
kanban-md show <ID>
```

Done when a task is claimed and you have read its details.

If `todo` is empty:
```bash
kanban-md pick --claim <agent> --status backlog --move in-progress
```

### Create and claim

```bash
kanban-md create "TITLE" --priority high --tags bug --claim <agent>
kanban-md edit <ID> --body "Full description..."
```

Done when the task exists and is claimed.

### Progress note (renews claim, appends without overwriting)

```bash
kanban-md edit <ID> -a "Done X, running tests." -t --claim <agent>
```

Done when the note is appended and the claim is refreshed.

### Handoff / park

```bash
kanban-md handoff <ID> --claim <agent> \
  --note "Ready to merge: branch task/<ID>-…; waiting for: ..." \
  -t --release
```

Done when the task is in review with a handoff note and the claim is released.

### Resume a parked task

```bash
kanban-md edit <ID> --claim <agent>                  # re-claim
kanban-md edit <ID> --unblock --claim <agent>        # unblock (if blocked)
kanban-md move <ID> in-progress --claim <agent>      # move back
```

Done when the task is re-claimed and ready to work.

### Finish

```bash
kanban-md edit <ID> --release
kanban-md move <ID> done
```

Done when the claim is released and the task is in done.
