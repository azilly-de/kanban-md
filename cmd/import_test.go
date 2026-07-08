package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/antopolskiy/kanban-md/internal/config"
	"github.com/antopolskiy/kanban-md/internal/task"
)

func TestValidateImportSpec_EmptyTasks(t *testing.T) {
	err := validateImportSpec(&importSpec{Tasks: []importTask{}})
	if err == nil {
		t.Fatal("expected error for empty tasks")
	}
}

func TestValidateImportSpec_MissingParentTitle(t *testing.T) {
	err := validateImportSpec(&importSpec{
		Parent: &importParent{Title: ""},
		Tasks:  []importTask{{Ref: "T0", Title: "Task"}},
	})
	if err == nil {
		t.Fatal("expected error for missing parent title")
	}
}

func TestValidateImportSpec_MissingRef(t *testing.T) {
	err := validateImportSpec(&importSpec{
		Tasks: []importTask{{Title: "No ref"}},
	})
	if err == nil {
		t.Fatal("expected error for missing ref")
	}
}

func TestValidateImportSpec_DuplicateRef(t *testing.T) {
	err := validateImportSpec(&importSpec{
		Tasks: []importTask{
			{Ref: "A", Title: "Task A"},
			{Ref: "A", Title: "Task B"},
		},
	})
	if err == nil {
		t.Fatal("expected error for duplicate ref")
	}
}

func TestValidateImportSpec_MissingTitle(t *testing.T) {
	err := validateImportSpec(&importSpec{
		Tasks: []importTask{{Ref: "A"}},
	})
	if err == nil {
		t.Fatal("expected error for missing title")
	}
}

func TestValidateImportSpec_SelfRefDep(t *testing.T) {
	err := validateImportSpec(&importSpec{
		Tasks: []importTask{
			{Ref: "A", Title: "Task A", DependsOn: []string{"A"}},
		},
	})
	if err == nil {
		t.Fatal("expected error for self-referencing dependency")
	}
}

func TestValidateImportSpec_UnknownDepRef(t *testing.T) {
	err := validateImportSpec(&importSpec{
		Tasks: []importTask{
			{Ref: "A", Title: "Task A", DependsOn: []string{"Z"}},
		},
	})
	if err == nil {
		t.Fatal("expected error for unknown dep ref")
	}
}

func TestValidateImportSpec_RefOrdering(t *testing.T) {
	err := validateImportSpec(&importSpec{
		Tasks: []importTask{
			{Ref: "A", Title: "Task A"},
			{Ref: "B", Title: "Task B", DependsOn: []string{"C"}},
			{Ref: "C", Title: "Task C"},
		},
	})
	if err == nil {
		t.Fatal("expected error for ref used before declaration")
	}
}

func TestValidateImportSpec_Valid(t *testing.T) {
	err := validateImportSpec(&importSpec{
		Parent: &importParent{Title: "Parent"},
		Tasks: []importTask{
			{Ref: "A", Title: "Task A"},
			{Ref: "B", Title: "Task B", DependsOn: []string{"A"}},
		},
	})
	if err != nil {
		t.Errorf("unexpected error for valid spec: %v", err)
	}
}

func TestApplyImportTaskFields_AllFields(t *testing.T) {
	cfg := config.NewDefault("test")
	st := &importTask{
		Ref:      "T0",
		Status:   "todo",
		Priority: "high",
		Tags:     []string{"backend", "api"},
		Body:     "body text",
		Assignee: "alice",
		Class:    "expedite",
		Due:      "2025-12-31",
		Estimate: "3d",
	}
	tsk := &task.Task{}
	if err := applyImportTaskFields(tsk, st, cfg); err != nil {
		t.Fatal(err)
	}
	if tsk.Status != "todo" {
		t.Errorf("status = %q, want todo", tsk.Status)
	}
	if tsk.Priority != "high" {
		t.Errorf("priority = %q, want high", tsk.Priority)
	}
	if len(tsk.Tags) != 2 || tsk.Tags[0] != "backend" {
		t.Errorf("tags = %v, want [backend api]", tsk.Tags)
	}
	if tsk.Body != "body text" {
		t.Errorf("body = %q, want 'body text'", tsk.Body)
	}
	if tsk.Assignee != "alice" {
		t.Errorf("assignee = %q, want alice", tsk.Assignee)
	}
	if tsk.Class != "expedite" {
		t.Errorf("class = %q, want expedite", tsk.Class)
	}
	if tsk.Due == nil || tsk.Due.String() != "2025-12-31" {
		t.Errorf("due = %v, want 2025-12-31", tsk.Due)
	}
	if tsk.Estimate != "3d" {
		t.Errorf("estimate = %q, want 3d", tsk.Estimate)
	}
}

func TestApplyImportTaskFields_DefaultPriority(t *testing.T) {
	cfg := config.NewDefault("test")
	st := &importTask{Ref: "T0", Priority: ""}
	tsk := &task.Task{}

	if err := applyImportTaskFields(tsk, st, cfg); err != nil {
		t.Fatal(err)
	}
	if tsk.Priority != "" {
		t.Errorf("priority should not be set when empty, got %q", tsk.Priority)
	}
}

func TestApplyImportTaskFields_BodyFile(t *testing.T) {
	cfg := config.NewDefault("test")
	dir := t.TempDir()
	bodyPath := filepath.Join(dir, "body.md")
	if err := os.WriteFile(bodyPath, []byte("file body content"), 0o600); err != nil {
		t.Fatal(err)
	}

	st := &importTask{Ref: "T0", BodyFile: bodyPath}
	tsk := &task.Task{}

	if err := applyImportTaskFields(tsk, st, cfg); err != nil {
		t.Fatal(err)
	}
	if tsk.Body != "file body content" {
		t.Errorf("body = %q, want 'file body content'", tsk.Body)
	}
}

func TestApplyImportTaskFields_BodyFileNotFound(t *testing.T) {
	cfg := config.NewDefault("test")
	st := &importTask{Ref: "T0", BodyFile: "/nonexistent/path.md"}
	tsk := &task.Task{}

	if err := applyImportTaskFields(tsk, st, cfg); err == nil {
		t.Fatal("expected error for nonexistent body_file")
	}
}

func TestApplyImportTaskFields_InvalidDue(t *testing.T) {
	cfg := config.NewDefault("test")
	st := &importTask{Ref: "T0", Due: "not-a-date"}
	tsk := &task.Task{}

	if err := applyImportTaskFields(tsk, st, cfg); err == nil {
		t.Fatal("expected error for invalid due date")
	}
}

func TestApplyImportTaskFields_BodyTakesPrecedence(t *testing.T) {
	cfg := config.NewDefault("test")
	dir := t.TempDir()
	bodyPath := filepath.Join(dir, "body.md")
	if err := os.WriteFile(bodyPath, []byte("file content"), 0o600); err != nil {
		t.Fatal(err)
	}

	// When both Body and BodyFile are set, Body should take precedence.
	st := &importTask{Ref: "T0", Body: "inline body", BodyFile: bodyPath}
	tsk := &task.Task{}

	if err := applyImportTaskFields(tsk, st, cfg); err != nil {
		t.Fatal(err)
	}
	if tsk.Body != "inline body" {
		t.Errorf("body = %q, want 'inline body'", tsk.Body)
	}
}

func TestReadImportInput_FromStdin(t *testing.T) {
	tmp := t.TempDir()
	oldStdin := os.Stdin
	defer func() { os.Stdin = oldStdin }()

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(`{"tasks": [{"ref": "T0", "title": "Test"}]}`)); err != nil {
		t.Fatal(err)
	}
	w.Close()
	os.Stdin = r

	data, err := readImportInput([]string{})
	if err != nil {
		t.Fatal(err)
	}
	if len(data) == 0 {
		t.Fatal("expected data from stdin")
	}
	_ = tmp
}

func TestReadImportInput_FromFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "spec.json")
	spec := `{"tasks": [{"ref": "T0", "title": "Test"}]}`
	if err := os.WriteFile(path, []byte(spec), 0o600); err != nil {
		t.Fatal(err)
	}

	data, err := readImportInput([]string{path})
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != spec {
		t.Errorf("data = %q, want %q", string(data), spec)
	}
}

func TestReadImportInput_FileNotFound(t *testing.T) {
	_, err := readImportInput([]string{"/nonexistent/spec.json"})
	if err == nil {
		t.Fatal("expected error for nonexistent file")
	}
}

func TestReadImportInput_DashStdin(t *testing.T) {
	tmp := t.TempDir()
	oldStdin := os.Stdin
	defer func() { os.Stdin = oldStdin }()

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(`{"tasks": []}`)); err != nil {
		t.Fatal(err)
	}
	w.Close()
	os.Stdin = r

	data, err := readImportInput([]string{"-"})
	if err != nil {
		t.Fatal(err)
	}
	if len(data) == 0 {
		t.Fatal("expected data from stdin with '-' argument")
	}
	_ = tmp
}

func TestParseImportSpec_ValidJSON(t *testing.T) {
	data := []byte(`{"tasks": [{"ref": "T0", "title": "Test"}]}`)
	spec, err := parseImportSpec(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(spec.Tasks) != 1 {
		t.Fatalf("tasks count = %d, want 1", len(spec.Tasks))
	}
	if spec.Tasks[0].Ref != "T0" {
		t.Errorf("ref = %q, want T0", spec.Tasks[0].Ref)
	}
}

func TestParseImportSpec_ValidYAML(t *testing.T) {
	data := []byte("tasks:\n  - ref: Y0\n    title: YAML task\n")
	spec, err := parseImportSpec(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(spec.Tasks) != 1 {
		t.Fatalf("tasks count = %d, want 1", len(spec.Tasks))
	}
	if spec.Tasks[0].Ref != "Y0" {
		t.Errorf("ref = %q, want Y0", spec.Tasks[0].Ref)
	}
}

func TestParseImportSpec_InvalidYAML(t *testing.T) {
	_, err := parseImportSpec([]byte(": invalid yaml"))
	if err == nil {
		t.Fatal("expected error for invalid YAML")
	}
}
