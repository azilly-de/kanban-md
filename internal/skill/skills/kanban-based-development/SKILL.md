---
name: kanban-based-development
description: >
  Autonomous, parallel-safe development workflow using kanban-md.
  Use when the user asks to work through tasks, do kanban-based development,
  or when multiple agents need to coordinate work on the same codebase.
  Optimized for explicit handoffs and a "defer to user" protocol when
  human intervention is required.
allowed-tools:
  - Bash(kanban-md *)
  - Bash(kbmd *)
  - Bash(git *)
  - Bash(go *)
  - Bash(golangci-lint *)
  - Bash(awk *)
---
<!-- kanban-md-skill-version: 0.31.0 -->

# Kanban-Based Development

Autonomous, parallel-safe development using `kanban-md` to coordinate work
on a shared board. The core loop is the **worktree loop**: pick → worktree →
implement → merge → done. Claims prevent duplicate work; `review` is the
waiting room for handoffs, user decisions, and merges.

## Setup

At session start, determine board home and agent identity:

```bash
cd <the canonical repo directory that owns the shared board>
pwd                                 # remember this as <board-home>
kanban-md agent-name                # remember the output as <agent>
kanban-md board --compact           # orient: active, blocked, overdue
```

Keep two shells open:
- **Board shell** at `<board-home>` for kanban-md commands
- **Worktree shell** at the task worktree for code changes

## Worktree Loop

Before iterating, ensure board home is on `main`:

```bash
cd <board-home>
git status                          # confirm on main, clean
```

### 1) Pick and claim (**pick-and-claim**)

From board home:

```bash
kanban-md pick --claim <agent> --status todo --move in-progress
kanban-md show <ID>                 # read the full task
```

If `todo` is empty:
```bash
kanban-md pick --claim <agent> --status backlog --move in-progress
```

This is atomic — if another agent claims the task between your list and
claim, `pick` handles it safely. **Done when a task is claimed and you
have read its details.**

### 2) Worktree isolation (**worktree isolation**)

```bash
git worktree add ../kanban-md-task-<ID> -b task/<ID>-<kebab-description>
cd ../kanban-md-task-<ID>
```

Skip a worktree only for non-conflicting work (board-only changes,
untracked research reports). If you touch tracked code/config, use a
worktree. **Done when the branch is checked out in a separate worktree
directory.**

### 3) Implement, test, commit

Smallest change that satisfies the task. For bugs, write a failing test
first (TDD), then fix.

```bash
go test ./...                       # or the project's test command
golangci-lint run ./...
git add <files>
git commit -m "feat: <description>"
```

**Done when tests pass, lint is clean, and changes are committed in the
worktree.**

#### Progress notes (recommended)

From board home, after major steps:

```bash
kanban-md edit <ID> --append-body "Done X, now running tests." --timestamp --claim <agent>
```

This appends without overwriting and renews the claim.

### 4) Merge to main

From board home:

```bash
cd <board-home>
git switch main
git status                          # confirm clean, no pending operations
git merge task/<ID>-<kebab-description>
go test ./...
golangci-lint run ./...
```

If you cannot merge (conflict requiring judgment, another merge in
progress), do **not** force. See [review-and-move-on](#review-and-move-on).
**Done when merged to main and checks pass on main.**

### 5) Mark done

Only after the merge is on main and checks pass:

```bash
kanban-md edit <ID> --release
kanban-md move <ID> done
```

**Done when the task appears in `done` on the board.**

### 6) Commit board changes (if board is git-tracked)

```bash
git add kanban/config.yml kanban/tasks/
git commit -m "chore(board): update task #<ID>"
```

**Done when board changes are committed on main.**

### 7) Cleanup (optional)

```bash
git worktree remove --force ../kanban-md-task-<ID>
git branch -d task/<ID>-<kebab-description>
```

## review-and-move-on

When you cannot continue (blocked, waiting on user, or cannot merge),
park the task cleanly and pick the next one.

### Defer-to-User Boundary

Default: take tasks all the way to `done`. Defer to the user (handoff
to `review`) only when you need:

- an important product/spec decision with multiple valid options
- credentials, access, or external actions (push, release, deploy, ENV)
- a merge conflict that requires judgment (not mechanical resolution)
- repeated test/lint failures you cannot resolve

### Handoff procedure

From board home:

```bash
kanban-md handoff <ID> --claim <agent> \
  --block "Waiting on user: <what you need>" \
  --note "## Handoff
- Current state:
- Branch (if any):
- Open questions (A/B):
- Next step:" \
  --timestamp --release
```

Include exact questions (prefer A/B), what you tried, and the minimal
next step after the user responds. Then pick the next task — do not idle.

### Resume a parked task

When the user responds and you can continue:

```bash
kanban-md edit <ID> --claim <agent>                  # re-claim
kanban-md edit <ID> --unblock --claim <agent>        # unblock (if blocked)
kanban-md move <ID> in-progress --claim <agent>      # move back
```

## Reference

### Multi-Agent Rules

**This board is shared.** Multiple agents and humans may work on it
simultaneously. The claim mechanic is the coordination primitive — it
prevents two agents from working on the same task.

- Claim before you change anything.
- One active task per agent. Keep at most one in `in-progress`.
- If a task is claimed by someone else, pick something else.
- Only release claims you own (or when the user asks).
- Always leave a handoff before parking a task.
- Refresh claims to avoid timeout: `kanban-md edit <ID> --claim <agent>`.

### Board Home Rule

- Always run `kanban-md` from board home (the canonical repo directory).
- Always do code changes in a task worktree. Never edit code in board home.
- Do not run multiple mutating kanban-md commands in parallel.
- If unsure about the shared board, run `kanban-md board --compact` to confirm.

### Status Meanings

| Status | Meaning |
|---|---|
| `in-progress` | Actively being worked by an agent right now |
| `review` | Waiting state: ready to merge, or waiting on user/decision/unblock |
| `done` | Merged to main (and checks pass) |

### When Nothing to Pick

If `pick` returns "no unblocked, unclaimed tasks found":

- Check blocked work: `kanban-md list --compact --blocked`
- Check waiting work: `kanban-md list --compact --status review`
- If everything is waiting on the user, ask targeted questions and stop — do not thrash the board.
