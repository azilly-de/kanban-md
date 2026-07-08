package task

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/antopolskiy/kanban-md/internal/date"
)

func TestWriteAndRead(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "001-test-task.md")

	due := date.New(2026, time.March, 15)
	original := &Task{
		ID:       1,
		Title:    "Test task",
		Status:   "todo",
		Priority: "high",
		Created:  time.Date(2026, 2, 7, 10, 0, 0, 0, time.UTC),
		Updated:  time.Date(2026, 2, 7, 10, 0, 0, 0, time.UTC),
		Assignee: "santiago",
		Tags:     []string{"backend", "api"},
		Due:      &due,
		Body:     "This is the task body.\n\n- Item 1\n- Item 2\n",
	}

	if err := Write(path, original); err != nil {
		t.Fatalf("Write() error: %v", err)
	}

	// Verify file was created.
	data, err := os.ReadFile(path) //nolint:gosec // test file path
	if err != nil {
		t.Fatalf("ReadFile error: %v", err)
	}
	content := string(data)
	if content[:4] != "---\n" {
		t.Errorf("file should start with ---\\n, got %q", content[:4])
	}

	// Read it back.
	loaded, err := Read(path)
	if err != nil {
		t.Fatalf("Read() error: %v", err)
	}

	if loaded.ID != 1 {
		t.Errorf("ID = %d, want 1", loaded.ID)
	}
	if loaded.Title != "Test task" {
		t.Errorf("Title = %q, want %q", loaded.Title, "Test task")
	}
	if loaded.Status != "todo" {
		t.Errorf("Status = %q, want %q", loaded.Status, "todo")
	}
	if loaded.Assignee != "santiago" {
		t.Errorf("Assignee = %q, want %q", loaded.Assignee, "santiago")
	}
	if loaded.Due == nil || loaded.Due.String() != "2026-03-15" {
		t.Errorf("Due = %v, want 2026-03-15", loaded.Due)
	}
	if loaded.Body != "This is the task body.\n\n- Item 1\n- Item 2\n" {
		t.Errorf("Body = %q", loaded.Body)
	}
	if loaded.File != path {
		t.Errorf("File = %q, want %q", loaded.File, path)
	}
}

func TestWriteNoBody(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "002-no-body.md")

	task := &Task{
		ID:       2,
		Title:    "No body task",
		Status:   "backlog",
		Priority: "low",
		Created:  time.Now(),
		Updated:  time.Now(),
	}

	if err := Write(path, task); err != nil {
		t.Fatalf("Write() error: %v", err)
	}

	loaded, err := Read(path)
	if err != nil {
		t.Fatalf("Read() error: %v", err)
	}

	if loaded.Body != "" {
		t.Errorf("Body = %q, want empty", loaded.Body)
	}
}

func TestWriteAndRename_SameTitle(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "001-same-title.md")
	task := &Task{
		ID:       1,
		Title:    "same title",
		Status:   "todo",
		Priority: "medium",
		Created:  time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		Updated:  time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
	}
	if err := Write(path, task); err != nil {
		t.Fatal(err)
	}

	newPath, err := WriteAndRename(path, task, "same title")
	if err != nil {
		t.Fatalf("WriteAndRename() error: %v", err)
	}
	if newPath != path {
		t.Errorf("newPath = %q, want %q (same title should not rename)", newPath, path)
	}
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Error("original file should still exist when title is unchanged")
	}
}

func TestWriteAndRename_DifferentTitle(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "001-old-title.md")
	task := &Task{
		ID:       1,
		Title:    "new-title",
		Status:   "todo",
		Priority: "medium",
		Created:  time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		Updated:  time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
	}
	if err := Write(path, task); err != nil {
		t.Fatal(err)
	}

	newPath, err := WriteAndRename(path, task, "old-title")
	if err != nil {
		t.Fatalf("WriteAndRename() error: %v", err)
	}

	expected := filepath.Join(dir, "001-new-title.md")
	if newPath != expected {
		t.Errorf("newPath = %q, want %q", newPath, expected)
	}
	if _, err := os.Stat(newPath); os.IsNotExist(err) {
		t.Error("new file should exist after rename")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("old file should be removed after rename")
	}
}

func TestWriteAndRename_RemoveOldFileError(t *testing.T) {
	dir := t.TempDir()
	subdir := filepath.Join(dir, "testdir")
	if err := os.Mkdir(subdir, 0o750); err != nil {
		t.Fatal(err)
	}

	// Create a non-empty directory at the old file path so os.Remove fails.
	oldPath := filepath.Join(subdir, "001-old.md")
	if err := os.Mkdir(oldPath, 0o750); err != nil {
		t.Fatal(err)
	}
	dummyFile := filepath.Join(oldPath, "dummy")
	if err := os.WriteFile(dummyFile, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}

	task := &Task{
		ID:       1,
		Title:    "new-title",
		Status:   "todo",
		Priority: "medium",
		Created:  time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		Updated:  time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
	}

	_, err := WriteAndRename(oldPath, task, "old-title")
	if err == nil {
		t.Fatal("expected error when os.Remove fails")
	}
	if !strings.Contains(err.Error(), "removing old file") {
		t.Errorf("error = %v, want 'removing old file'", err)
	}
}

func TestReadMissingRequiredFields(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "001-missing-fields.md")
	content := `---
title: Missing id
status: backlog
priority: medium
created: 2026-02-24T12:00:00Z
updated: 2026-02-24T12:00:00Z
---
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	_, err := Read(path)
	if err == nil {
		t.Fatal("expected error for missing required field")
	}
	if !strings.Contains(err.Error(), "missing required field: id") {
		t.Fatalf("error = %v, want missing required field message", err)
	}
}
