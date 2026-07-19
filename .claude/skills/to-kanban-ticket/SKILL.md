---
name: to-kanban-ticket
description: >
  Break a plan, spec, or the current conversation into tracer-bullet
  tickets on the kanban-md board, each wired with its blocking edges
  as dependencies.
disable-model-invocation: true
---

# To Kanban Ticket

Break a plan, spec, or conversation into **tracer bullet** tickets — narrow,
complete vertical slices — on the kanban-md board. Each ticket declares the
tickets that **block** it, wired as `--add-dep` dependencies.

## Process

### 1. Gather context

Work from whatever is already in the conversation context. If the user passes
a reference (a spec path, an issue number or URL) as an argument, fetch it
and read its full body and comments.

Done when you can enumerate the concrete pieces of work and their rough
ordering.

### 2. Explore the codebase (optional)

If you have not already explored the codebase, do so to understand the current
state of the code. Ticket titles and descriptions should use the project's
domain glossary vocabulary, and respect ADRs in the area you're touching.

Look for opportunities to prefactor the code to make the implementation
easier. "Make the change easy, then make the easy change."

Done when you understand the relevant code areas and any prefactoring
opportunities.

### 3. Draft vertical slices

Break the work into **tracer bullet** tickets.

<vertical-slice-rules>

- Each slice cuts a narrow but COMPLETE path through every layer (schema,
  API, UI, tests) — vertical, NOT a horizontal slice of one layer
- A completed slice is demoable or verifiable on its own
- Each slice is sized to fit in a single fresh context window
- Any prefactoring should be done first

</vertical-slice-rules>

Give each ticket its **blocking edges** — the other tickets that must complete
before it can start. A ticket with no blockers can start immediately.

**Wide refactors are the exception to vertical slicing.** A **wide refactor**
is one mechanical change — rename a column, retype a shared symbol — whose
**blast radius** fans across the whole codebase, so a single edit breaks
thousands of call sites at once and no vertical slice can land green. Don't
force it into a tracer bullet; sequence it as **expand–contract**. First
expand: add the new form beside the old so nothing breaks. Then migrate the
call sites over in batches sized by blast radius (per package, per directory),
each batch its own ticket blocked by the expand, keeping CI green batch to
batch because the old form still exists. Finally contract: delete the old form
once no caller remains, in a ticket blocked by every migrate batch. When even
the batches can't stay green alone, keep the sequence but let them share an
integration branch that all block a final integrate-and-verify ticket — green
is promised only there.

Done when each ticket is a complete vertical slice with its blocking edges
identified.

### 4. Quiz the user

Present the proposed breakdown as a numbered list. For each ticket, show:

- **Title**: short descriptive name
- **Blocked by**: which other tickets (if any) must complete first
- **What it delivers**: the end-to-end behaviour this ticket makes work

Ask the user:

- Does the granularity feel right? (too coarse / too fine)
- Are the blocking edges correct — does each ticket only depend on tickets
  that genuinely gate it?
- Should any tickets be merged or split further?

Iterate until the user approves the breakdown.

Done when the user approves the breakdown.

### 5. Create tickets on the board

Check the board state first to discover valid statuses, priorities, and tags:

```bash
kanban-md board --compact
```

Create each approved ticket as a kanban-md task. Order matters: create
blockers first so their IDs are available to wire as dependencies.

For each ticket:

```bash
kanban-md create "TITLE" --priority medium --tags TAGS --body "DESCRIPTION"
```

Note the returned ID. Wire its blocking edges using the IDs of its upstream
tickets:

```bash
kanban-md edit ID --add-dep BLOCKER_ID
```

Keep the status at `backlog` after creation — the claiming agent will advance
it via `pick --move`. Only modify existing tasks when the user explicitly
asks.

Before wiring a dependency, verify the target ticket does not (transitively)
depend on the current ticket to avoid creating cycles.

Done when all tickets exist on the board with their dependencies wired and
the user has been shown the full list of created task IDs.

## Task Body Conventions

Use this structure for each ticket's body:

```
## What to build

The end-to-end behaviour from the user's perspective — not a layer-by-layer
implementation list.

## Acceptance criteria

- [ ] Criterion 1
- [ ] Criterion 2

## Blocked by

- ID / title of each blocking ticket, or "None — can start immediately"
```

Avoid specific file paths or code snippets — they go stale fast. Exception: if
a prototype produced a snippet that encodes a decision more precisely than
prose can (state machine, reducer, schema, type shape), inline it and note
briefly that it came from a prototype.
