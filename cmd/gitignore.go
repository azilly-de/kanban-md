package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	gitignoreFileMode = 0o600
)

func isInsideGitRepo(dir string) bool {
	dir = filepath.Dir(dir)
	for {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			return true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return false
		}
		dir = parent
	}
}

func ensureGitignoreForBoard(kanbanDir string, policy string) error {
	switch policy {
	case "no":
		return nil
	case "yes":
		// proceed
	case "auto":
		if !isInsideGitRepo(kanbanDir) {
			return nil
		}
	default:
		return fmt.Errorf("invalid --gitignore value %q (use: auto, yes, no)", policy)
	}

	gitignorePath, entry, err := gitignoreTarget(kanbanDir)
	if err != nil {
		return err
	}

	return ensureGitignoreEntry(gitignorePath, entry)
}

func gitignoreTarget(kanbanDir string) (string, string, error) {
	absDir, err := filepath.Abs(kanbanDir)
	if err != nil {
		return "", "", fmt.Errorf("resolving path: %w", err)
	}

	parentDir := filepath.Dir(absDir)
	entry := filepath.Base(absDir)
	if entry == "" || entry == "." {
		return "", "", fmt.Errorf("invalid kanban directory %q", kanbanDir)
	}

	return filepath.Join(parentDir, ".gitignore"), entry + "/", nil
}

func ensureGitignoreEntry(gitignorePath, entry string) error {
	entry = sanitizeGitignoreEntry(entry)
	contents, err := os.ReadFile(gitignorePath) //nolint:gosec // path is derived from validated kanban directory provided by the caller
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("reading .gitignore: %w", err)
	}

	if err == nil && hasGitignoreEntry(contents, entry) {
		return nil
	}

	if os.IsNotExist(err) {
		return os.WriteFile(gitignorePath, []byte(entry+"\n"), gitignoreFileMode)
	}

	f, err := os.OpenFile(gitignorePath, os.O_APPEND|os.O_WRONLY, gitignoreFileMode) //nolint:gosec // path is derived from validated kanban directory provided by the caller
	if err != nil {
		return fmt.Errorf("opening .gitignore: %w", err)
	}
	defer func() {
		_ = f.Close()
	}()

	if len(contents) > 0 && contents[len(contents)-1] != '\n' {
		if _, err := f.WriteString("\n"); err != nil {
			return fmt.Errorf("updating .gitignore: %w", err)
		}
	}

	if _, err := f.WriteString(entry + "\n"); err != nil {
		return fmt.Errorf("updating .gitignore: %w", err)
	}
	return nil
}

func hasGitignoreEntry(contents []byte, entry string) bool {
	for _, line := range strings.Split(string(contents), "\n") {
		if strings.TrimSpace(line) == entry {
			return true
		}
	}
	return false
}

func sanitizeGitignoreEntry(entry string) string {
	clean := strings.TrimSpace(filepath.ToSlash(entry))
	clean = strings.TrimSuffix(clean, "/")
	return clean + "/"
}
