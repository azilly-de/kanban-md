package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"

	"github.com/antopolskiy/kanban-md/internal/config"
)

// newCreateCmd creates a fresh cobra command with create flags for testing.
func newCreateCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "test"}
	cmd.Flags().String("title", "", "")
	cmd.Flags().String("status", "", "")
	cmd.Flags().String("priority", "", "")
	cmd.Flags().String("assignee", "", "")
	cmd.Flags().StringSlice("tags", nil, "")
	cmd.Flags().String("due", "", "")
	cmd.Flags().String("estimate", "", "")
	cmd.Flags().Int("parent", 0, "")
	cmd.Flags().IntSlice("depends-on", nil, "")
	cmd.Flags().String("body", "", "")
	cmd.Flags().String("class", "", "")
	cmd.Flags().String("claim", "", "")
	return cmd
}

func TestBuildCreateParams_Status(t *testing.T) {
	cmd := newCreateCmd()
	_ = cmd.Flags().Set("status", "in-progress")

	params, err := buildCreateParams(cmd, "Test task")
	if err != nil {
		t.Fatal(err)
	}
	if params.Status != "in-progress" {
		t.Errorf("status = %q, want %q", params.Status, "in-progress")
	}
}

func TestBuildCreateParams_Priority(t *testing.T) {
	cmd := newCreateCmd()
	_ = cmd.Flags().Set("priority", priorityHigh)

	params, err := buildCreateParams(cmd, "Test task")
	if err != nil {
		t.Fatal(err)
	}
	if params.Priority != priorityHigh {
		t.Errorf("priority = %q, want %q", params.Priority, priorityHigh)
	}
}

func TestBuildCreateParams_Assignee(t *testing.T) {
	cmd := newCreateCmd()
	_ = cmd.Flags().Set("assignee", "alice")

	params, err := buildCreateParams(cmd, "Test task")
	if err != nil {
		t.Fatal(err)
	}
	if params.Assignee != "alice" {
		t.Errorf("assignee = %q, want %q", params.Assignee, "alice")
	}
}

func TestBuildCreateParams_Tags(t *testing.T) {
	cmd := newCreateCmd()
	_ = cmd.Flags().Set("tags", "bug,urgent")

	params, err := buildCreateParams(cmd, "Test task")
	if err != nil {
		t.Fatal(err)
	}
	if len(params.Tags) != 2 || params.Tags[0] != "bug" || params.Tags[1] != "urgent" {
		t.Errorf("tags = %v, want [bug, urgent]", params.Tags)
	}
}

func TestBuildCreateParams_Due(t *testing.T) {
	cmd := newCreateCmd()
	_ = cmd.Flags().Set("due", "2025-06-15")

	params, err := buildCreateParams(cmd, "Test task")
	if err != nil {
		t.Fatal(err)
	}
	if params.Due == nil {
		t.Fatal("due should be set")
	}
	if params.Due.Year() != 2025 || params.Due.Month() != 6 || params.Due.Day() != 15 {
		t.Errorf("due = %v, want 2025-06-15", params.Due)
	}
}

func TestBuildCreateParams_InvalidDue(t *testing.T) {
	cmd := newCreateCmd()
	_ = cmd.Flags().Set("due", "not-a-date")

	_, err := buildCreateParams(cmd, "Test task")
	if err == nil {
		t.Fatal("expected error for invalid due date")
	}
}

func TestBuildCreateParams_Estimate(t *testing.T) {
	cmd := newCreateCmd()
	_ = cmd.Flags().Set("estimate", "4h")

	params, err := buildCreateParams(cmd, "Test task")
	if err != nil {
		t.Fatal(err)
	}
	if params.Estimate != "4h" {
		t.Errorf("estimate = %q, want %q", params.Estimate, "4h")
	}
}

func TestBuildCreateParams_Parent(t *testing.T) {
	cmd := newCreateCmd()
	_ = cmd.Flags().Set("parent", "5")

	params, err := buildCreateParams(cmd, "Test task")
	if err != nil {
		t.Fatal(err)
	}
	if params.Parent == nil || *params.Parent != 5 {
		t.Errorf("parent = %v, want 5", params.Parent)
	}
}

func TestBuildCreateParams_DependsOn(t *testing.T) {
	cmd := newCreateCmd()
	_ = cmd.Flags().Set("depends-on", "2,3")

	params, err := buildCreateParams(cmd, "Test task")
	if err != nil {
		t.Fatal(err)
	}
	if len(params.DependsOn) != 2 || params.DependsOn[0] != 2 || params.DependsOn[1] != 3 {
		t.Errorf("depends_on = %v, want [2, 3]", params.DependsOn)
	}
}

func TestBuildCreateParams_Body(t *testing.T) {
	cmd := newCreateCmd()
	_ = cmd.Flags().Set("body", "task description")

	params, err := buildCreateParams(cmd, "Test task")
	if err != nil {
		t.Fatal(err)
	}
	if params.Body != "task description" {
		t.Errorf("body = %q, want %q", params.Body, "task description")
	}
}

func TestBuildCreateParams_Class(t *testing.T) {
	cmd := newCreateCmd()
	_ = cmd.Flags().Set("class", "expedite")

	params, err := buildCreateParams(cmd, "Test task")
	if err != nil {
		t.Fatal(err)
	}
	if params.Class != "expedite" {
		t.Errorf("class = %q, want %q", params.Class, "expedite")
	}
}

func TestBuildCreateParams_Claim(t *testing.T) {
	cmd := newCreateCmd()
	_ = cmd.Flags().Set("claim", "agent-test")

	params, err := buildCreateParams(cmd, "Test task")
	if err != nil {
		t.Fatal(err)
	}
	if params.Claimant != "agent-test" {
		t.Errorf("claimant = %q, want %q", params.Claimant, "agent-test")
	}
}

func TestBuildCreateParams_NoFlags(t *testing.T) {
	cmd := newCreateCmd()
	params, err := buildCreateParams(cmd, "Test task")
	if err != nil {
		t.Fatal(err)
	}
	if params.Status != "" {
		t.Errorf("status should be empty, got %q", params.Status)
	}
	if params.Priority != "" {
		t.Errorf("priority should be empty, got %q", params.Priority)
	}
}

func TestRunCreate_Integration(t *testing.T) {
	kanbanDir := setupBoard(t)

	oldFlagDir := flagDir
	flagDir = kanbanDir
	t.Cleanup(func() { flagDir = oldFlagDir })

	setFlags(t, false, true, false)
	r, w := captureStdout(t)

	cmd := newCreateCmd()
	_ = cmd.Flags().Set("priority", priorityHigh)
	_ = cmd.Flags().Set("tags", "test")

	err := runCreate(cmd, []string{"Test task title"})

	got := drainPipe(t, r, w)

	if err != nil {
		t.Fatalf("runCreate error: %v", err)
	}
	if !containsSubstring(got, "Created task #1") {
		t.Errorf("expected 'Created task #1' in output, got: %s", got)
	}
	if !containsSubstring(got, "Test task title") {
		t.Errorf("expected title in output, got: %s", got)
	}

	// Verify the file was created.
	entries, err := os.ReadDir(filepath.Join(kanbanDir, "tasks"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 task file, got %d", len(entries))
	}

	// Verify config was updated.
	cfg, err := config.Load(kanbanDir)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.NextID != 2 {
		t.Errorf("NextID = %d, want 2", cfg.NextID)
	}
}

func TestRunCreate_JSONOutput(t *testing.T) {
	kanbanDir := setupBoard(t)

	oldFlagDir := flagDir
	flagDir = kanbanDir
	t.Cleanup(func() { flagDir = oldFlagDir })

	setFlags(t, true, false, false)
	r, w := captureStdout(t)

	cmd := newCreateCmd()
	err := runCreate(cmd, []string{"JSON test"})

	got := drainPipe(t, r, w)

	if err != nil {
		t.Fatalf("runCreate error: %v", err)
	}
	if !containsSubstring(got, `"title": "JSON test"`) {
		t.Errorf("expected JSON output with title, got: %s", got)
	}
}

func TestResolveCreateTitle_Positional(t *testing.T) {
	cmd := newCreateCmd()
	title, err := resolveCreateTitle(cmd, []string{"My task"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if title != "My task" {
		t.Errorf("title = %q, want %q", title, "My task")
	}
}

func TestResolveCreateTitle_Flag(t *testing.T) {
	cmd := newCreateCmd()
	_ = cmd.Flags().Set("title", "Flag task")
	title, err := resolveCreateTitle(cmd, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if title != "Flag task" {
		t.Errorf("title = %q, want %q", title, "Flag task")
	}
}

func TestResolveCreateTitle_BothError(t *testing.T) {
	cmd := newCreateCmd()
	_ = cmd.Flags().Set("title", "Flag task")
	_, err := resolveCreateTitle(cmd, []string{"Positional task"})
	if err == nil {
		t.Fatal("expected error when both positional and --title provided")
	}
}

func TestResolveCreateTitle_NeitherError(t *testing.T) {
	cmd := newCreateCmd()
	_, err := resolveCreateTitle(cmd, nil)
	if err == nil {
		t.Fatal("expected error when no title provided")
	}
}
