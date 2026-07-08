package cmd

import (
	"testing"

	"github.com/antopolskiy/kanban-md/internal/board"
)

func depsResult() *board.DepsOutput {
	dep1 := &board.DepResult{ID: 2, Title: "Dependency 2", Status: "in-progress"}
	dep3 := &board.DepResult{ID: 3, Title: "Dependency 3", Status: "backlog"}
	child := &board.DepResult{ID: 4, Title: "Child 4", Status: "todo"}
	return &board.DepsOutput{
		TaskID:     1,
		TaskTitle:  "Main task",
		Upstream:   []*board.DepResult{dep1, dep3},
		Downstream: []*board.DepResult{child},
		Parent:     nil,
		Children:   []*board.DepResult{child},
	}
}

func depsResultWithParent() *board.DepsOutput {
	parent := &board.DepResult{ID: 0, Title: "Parent task", Status: "done"}
	dep1 := &board.DepResult{ID: 2, Title: "Dependency 2", Status: "in-progress"}
	child := &board.DepResult{ID: 4, Title: "Child 4", Status: "todo"}
	return &board.DepsOutput{
		TaskID:     1,
		TaskTitle:  "Main task",
		Upstream:   []*board.DepResult{dep1},
		Downstream: nil,
		Parent:     parent,
		Children:   []*board.DepResult{child},
	}
}

func depsResultEmpty() *board.DepsOutput {
	return &board.DepsOutput{
		TaskID:     5,
		TaskTitle:  "Isolated task",
		Upstream:   nil,
		Downstream: nil,
		Parent:     nil,
		Children:   nil,
	}
}

func TestOutputDepsTable_Both(t *testing.T) {
	r, w := captureStdout(t)
	outputDepsTable(depsResult(), board.DepBoth)
	got := drainPipe(t, r, w)

	if !containsSubstring(got, "Main task") {
		t.Errorf("missing title in output: %s", got)
	}
	if !containsSubstring(got, "Dependency 2") {
		t.Errorf("missing upstream dep in output: %s", got)
	}
	if !containsSubstring(got, "Child 4") {
		t.Errorf("missing downstream dep in output: %s", got)
	}
}

func TestOutputDepsTable_Upstream(t *testing.T) {
	r, w := captureStdout(t)
	outputDepsTable(depsResult(), board.DepUpstream)
	got := drainPipe(t, r, w)

	if !containsSubstring(got, "Upstream") {
		t.Errorf("missing upstream section: %s", got)
	}
	if !containsSubstring(got, "Dependency 2") {
		t.Errorf("missing dep in output: %s", got)
	}
	if containsSubstring(got, "Downstream") {
		t.Errorf("downstream should not appear for upstream-only query: %s", got)
	}
}

func TestOutputDepsTable_Downstream(t *testing.T) {
	r, w := captureStdout(t)
	outputDepsTable(depsResult(), board.DepDownstream)
	got := drainPipe(t, r, w)

	if !containsSubstring(got, "Downstream") {
		t.Errorf("missing downstream section: %s", got)
	}
	if !containsSubstring(got, "Child 4") {
		t.Errorf("missing child in output: %s", got)
	}
	if containsSubstring(got, "Upstream") {
		t.Errorf("upstream should not appear for downstream-only query: %s", got)
	}
}

func TestOutputDepsTable_NoDeps(t *testing.T) {
	r, w := captureStdout(t)
	outputDepsTable(depsResultEmpty(), board.DepBoth)
	got := drainPipe(t, r, w)

	if !containsSubstring(got, "(none)") {
		t.Errorf("expected '(none)' for empty deps, got: %s", got)
	}
}

func TestOutputDepsTable_WithParent(t *testing.T) {
	r, w := captureStdout(t)
	outputDepsTable(depsResultWithParent(), board.DepBoth)
	got := drainPipe(t, r, w)

	if !containsSubstring(got, "Parent task") {
		t.Errorf("missing parent in output: %s", got)
	}
}

func TestOutputDepsCompact_Both(t *testing.T) {
	r, w := captureStdout(t)
	outputDepsCompact(depsResult(), board.DepBoth)
	got := drainPipe(t, r, w)

	if !containsSubstring(got, "#1 Main task") {
		t.Errorf("missing task ID/title: %s", got)
	}
	if !containsSubstring(got, "upstream:") {
		t.Errorf("missing upstream section: %s", got)
	}
	if !containsSubstring(got, "downstream:") {
		t.Errorf("missing downstream section: %s", got)
	}
}

func TestOutputDepsCompact_Empty(t *testing.T) {
	r, w := captureStdout(t)
	outputDepsCompact(depsResultEmpty(), board.DepBoth)
	got := drainPipe(t, r, w)

	if !containsSubstring(got, "upstream: (none)") {
		t.Errorf("expected '(none)' in output: %s", got)
	}
	if !containsSubstring(got, "downstream: (none)") {
		t.Errorf("expected '(none)' in output: %s", got)
	}
}

func TestOutputDepsCompact_WithParent(t *testing.T) {
	r, w := captureStdout(t)
	outputDepsCompact(depsResultWithParent(), board.DepBoth)
	got := drainPipe(t, r, w)

	if !containsSubstring(got, "parent:") {
		t.Errorf("missing parent section: %s", got)
	}
	if !containsSubstring(got, "#0[done]") {
		t.Errorf("missing parent details: %s", got)
	}
}

func TestOutputDeps_JSON(t *testing.T) {
	setFlags(t, true, false, false)
	r, w := captureStdout(t)
	if err := outputDeps(depsResult(), board.DepBoth); err != nil {
		t.Fatal(err)
	}
	got := drainPipe(t, r, w)

	if !containsSubstring(got, `"task_id": 1`) {
		t.Errorf("expected JSON output with task_id: %s", got)
	}
}

func TestOutputDeps_Table(t *testing.T) {
	setFlags(t, false, true, false)
	r, w := captureStdout(t)
	if err := outputDeps(depsResult(), board.DepBoth); err != nil {
		t.Fatal(err)
	}
	got := drainPipe(t, r, w)

	if !containsSubstring(got, "Main task") {
		t.Errorf("expected table output with title: %s", got)
	}
}

func TestOutputDeps_Compact(t *testing.T) {
	setFlags(t, false, false, true)
	r, w := captureStdout(t)
	if err := outputDeps(depsResult(), board.DepBoth); err != nil {
		t.Fatal(err)
	}
	got := drainPipe(t, r, w)

	if !containsSubstring(got, "#1 Main task") {
		t.Errorf("expected compact output: %s", got)
	}
}
