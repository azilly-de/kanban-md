package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/antopolskiy/kanban-md/internal/board"
	"github.com/antopolskiy/kanban-md/internal/config"
	"github.com/antopolskiy/kanban-md/internal/filelock"
	"github.com/antopolskiy/kanban-md/internal/task"
)

func (b *Board) handleCreateStart() {
	col := b.currentColumn()
	if col == nil {
		return
	}
	b.initCreateInputs()
	b.createIsEdit = false
	b.createEditID = 0
	b.createStatus = col.status
	b.createStep = stepTitle
	b.createPriority = b.defaultPriorityIndex()
	b.createTitleInput.SetValue("")
	b.createBodyInput.SetValue("")
	b.createTagsInput.SetValue("")
	b.view = viewCreate
	b.focusCreateField()
}

func (b *Board) handleEditStart() {
	t := b.selectedTask()
	if t == nil {
		return
	}

	b.initCreateInputs()
	b.createIsEdit = true
	b.createEditID = t.ID
	b.createStatus = t.Status
	b.createStep = stepTitle
	b.createPriority = b.cfg.PriorityIndex(t.Priority)
	if b.createPriority < 0 {
		b.createPriority = b.defaultPriorityIndex()
	}
	bodyText := strings.TrimSuffix(t.Body, "\n")
	tagText := strings.Join(t.Tags, ",")
	b.createTitleInput.SetValue(t.Title)
	b.createBodyInput.SetValue(bodyText)
	b.createTagsInput.SetValue(tagText)
	b.createTitleInput.SetCursor(len([]rune(t.Title)))
	b.createBodyInput.SetCursorColumn(len([]rune(bodyText)))
	b.createTagsInput.SetCursor(len([]rune(tagText)))
	b.focusCreateField()
	b.view = viewCreate
}

func (b *Board) defaultPriorityIndex() int {
	for i, p := range b.cfg.Priorities {
		if p == b.cfg.Defaults.Priority {
			return i
		}
	}
	return 0
}

func (b *Board) resetCreateState() {
	b.createIsEdit = false
	b.createEditID = 0
	b.createTitleInput.SetValue("")
	b.createBodyInput.SetValue("")
	b.createTagsInput.SetValue("")
	b.createTitleInput.Blur()
	b.createBodyInput.Blur()
	b.createTagsInput.Blur()
}

func (b *Board) handleCreateKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Esc always cancels the entire wizard.
	if msg.String() == keyEsc {
		b.resetCreateState()
		b.view = viewBoard
		return b, nil
	}

	// Ctrl+Enter submits the wizard from any step.
	if msg.String() == "ctrl+enter" || msg.String() == "ctrl+j" || msg.String() == "ctrl+m" {
		if b.createIsEdit {
			return b.executeEdit()
		}
		return b.executeCreate()
	}

	// Enter without Ctrl submits from single-line fields (title, tags, priority)
	// but allows newlines in the body field (textarea).
	if msg.String() == keyEnter && b.createStep != stepBody {
		if b.createIsEdit {
			return b.executeEdit()
		}
		return b.executeCreate()
	}

	// Alt+Enter submits from single-line fields (like Enter),
	// falls through to textarea for newline insertion in body.
	if msg.String() == "alt+enter" && b.createStep != stepBody {
		if b.createIsEdit {
			return b.executeEdit()
		}
		return b.executeCreate()
	}

	// Tab advances to next step.
	if msg.String() == "tab" {
		if b.createStep < stepCount-1 {
			b.createStep++
		}
		b.focusCreateField()
		return b, nil
	}

	// Shift+Tab goes back to previous step.
	if msg.String() == keyShiftTab {
		if b.createStep > 0 {
			b.createStep--
		}
		b.focusCreateField()
		return b, nil
	}

	switch b.createStep {
	case stepTitle:
		return b.handleCreateTitle(msg)
	case stepBody:
		return b.handleCreateBody(msg)
	case stepPriority:
		return b.handleCreatePriority(msg)
	case stepTags:
		return b.handleCreateTags(msg)
	}
	return b, nil
}

func (b *Board) handleCreateTitle(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	cmd := b.applyCreateTextInput(msg, &b.createTitleInput)
	if cmd != nil {
		return b, cmd
	}
	return b, nil
}

func (b *Board) handleCreateBody(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	m, cmd := b.createBodyInput.Update(msg)
	b.createBodyInput = m
	return b, cmd
}

func (b *Board) handleCreatePriority(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "j", keyDown:
		if b.createPriority < len(b.cfg.Priorities)-1 {
			b.createPriority++
		}
	case "k", keyUp:
		if b.createPriority > 0 {
			b.createPriority--
		}
	}
	return b, nil
}

func (b *Board) handleCreateTags(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	cmd := b.applyCreateTextInput(msg, &b.createTagsInput)
	if cmd != nil {
		return b, cmd
	}
	return b, nil
}

func (b *Board) initCreateInputs() {
	b.createTitleInput = textinput.New()
	b.createTitleInput.Prompt = ""
	b.createTagsInput = textinput.New()
	b.createTagsInput.Prompt = ""

	b.createBodyInput = textarea.New()
	b.createBodyInput.Prompt = ""
	b.createBodyInput.ShowLineNumbers = false
	b.createBodyInput.SetHeight(createBodyInputLines)
	b.createInputsReady = true

	b.applyCreateInputLayout()
}

func (b *Board) applyCreateTextInput(msg tea.KeyMsg, input *textinput.Model) tea.Cmd {
	m, cmd := input.Update(msg)
	*input = m
	return cmd
}

func (b *Board) focusCreateField() {
	if !b.createInputsReady {
		return
	}

	b.createTitleInput.Blur()
	b.createBodyInput.Blur()
	b.createTagsInput.Blur()

	switch b.createStep {
	case stepTitle:
		b.createTitleInput.Focus()
	case stepBody:
		b.createBodyInput.Focus()
	case stepTags:
		b.createTagsInput.Focus()
	}
}

func (b *Board) applyCreateInputLayout() {
	if !b.createInputsReady {
		return
	}

	inputWidth := b.createInputWidth("Title: ")
	if inputWidth <= 0 {
		return
	}

	b.createTitleInput.SetWidth(inputWidth)
	b.createTagsInput.SetWidth(inputWidth)
	b.createBodyInput.SetWidth(inputWidth)
	b.createBodyInput.SetHeight(createBodyInputLines)
}

func (b *Board) executeCreate() (tea.Model, tea.Cmd) {
	title := strings.TrimSpace(b.createTitleInput.Value())
	if title == "" {
		b.resetCreateState()
		b.view = viewBoard
		return b, nil
	}

	body := strings.TrimSpace(b.createBodyInput.Value())

	priority := b.selectedCreatePriority()
	tags := parseTagsCSV(b.createTagsInput.Value())

	// Acquire exclusive lock to prevent concurrent creates from
	// reading the same next_id and generating duplicate task IDs.
	unlock, err := filelock.Lock(filepath.Join(b.cfg.Dir(), ".lock"))
	if err != nil {
		b.err = fmt.Errorf("acquiring lock: %w", err)
		b.resetCreateState()
		b.view = viewBoard
		return b, nil
	}
	defer unlock() //nolint:errcheck // best-effort unlock

	// Reload config from disk to get the current NextID, since another
	// process may have created tasks while the TUI was running.
	freshCfg, err := config.Load(b.cfg.Dir())
	if err != nil {
		b.err = fmt.Errorf("reloading config: %w", err)
		b.resetCreateState()
		b.view = viewBoard
		return b, nil
	}
	b.cfg.NextID = freshCfg.NextID

	// Defense-in-depth: scan existing task files to find the actual max ID.
	// If NextID is stale (crash, manual edit, concurrent TUI create), bump it.
	maxID, err := task.MaxIDFromFiles(b.cfg.TasksPath())
	if err != nil {
		b.err = fmt.Errorf("scanning task files: %w", err)
		b.resetCreateState()
		b.view = viewBoard
		return b, nil
	}
	if maxID >= b.cfg.NextID {
		b.cfg.NextID = maxID + 1
	}

	now := b.now()
	id := b.cfg.NextID
	t := &task.Task{
		ID:       id,
		Title:    title,
		Status:   b.createStatus,
		Priority: priority,
		Class:    b.cfg.Defaults.Class,
		Tags:     tags,
		Body:     body,
		Created:  now,
		Updated:  now,
	}

	slug := task.GenerateSlug(title)
	filename := task.GenerateFilename(id, slug)
	path := filepath.Join(b.cfg.TasksPath(), filename)

	if err := task.Write(path, t); err != nil {
		b.err = fmt.Errorf("creating task: %w", err)
		b.resetCreateState()
		b.view = viewBoard
		return b, nil
	}

	b.cfg.NextID++
	if err := b.cfg.Save(); err != nil {
		b.err = fmt.Errorf("saving config after create: %w", err)
	} else {
		board.LogMutation(b.cfg.Dir(), "create", id, title)
	}

	b.resetCreateState()
	b.view = viewBoard
	b.loadTasks()
	b.selectTaskByID(id)
	return b, nil
}

func (b *Board) executeEdit() (tea.Model, tea.Cmd) {
	title := strings.TrimSpace(b.createTitleInput.Value())
	if title == "" {
		b.resetCreateState()
		b.view = viewBoard
		return b, nil
	}

	path, err := task.FindByID(b.cfg.TasksPath(), b.createEditID)
	if err != nil {
		b.err = fmt.Errorf("finding task #%d: %w", b.createEditID, err)
		b.resetCreateState()
		b.view = viewBoard
		return b, nil
	}

	tk, err := task.Read(path)
	if err != nil {
		b.err = fmt.Errorf("reading task #%d: %w", b.createEditID, err)
		b.resetCreateState()
		b.view = viewBoard
		return b, nil
	}

	oldTitle := tk.Title
	tk.Title = title
	tk.Body = strings.TrimSpace(b.createBodyInput.Value())
	tk.Priority = b.selectedCreatePriority()
	tk.Tags = parseTagsCSV(b.createTagsInput.Value())
	tk.Updated = b.now()

	if _, err := writeTaskAndRename(path, tk, oldTitle); err != nil {
		b.err = fmt.Errorf("editing task #%d: %w", b.createEditID, err)
	} else {
		board.LogMutation(b.cfg.Dir(), "edit", tk.ID, tk.Title)
	}

	taskID := b.createEditID
	b.resetCreateState()
	b.view = viewBoard
	b.loadTasks()
	b.selectTaskByID(taskID)
	return b, nil
}

func (b *Board) selectedCreatePriority() string {
	priority := b.cfg.Defaults.Priority
	if b.createPriority >= 0 && b.createPriority < len(b.cfg.Priorities) {
		priority = b.cfg.Priorities[b.createPriority]
	}
	return priority
}

func parseTagsCSV(raw string) []string {
	var tags []string
	for _, tag := range strings.Split(raw, ",") {
		tag = strings.TrimSpace(tag)
		if tag != "" {
			tags = append(tags, tag)
		}
	}
	return tags
}

func writeTaskAndRename(path string, t *task.Task, oldTitle string) (string, error) {
	newPath := path
	if t.Title != oldTitle {
		slug := task.GenerateSlug(t.Title)
		filename := task.GenerateFilename(t.ID, slug)
		newPath = filepath.Join(filepath.Dir(path), filename)
	}

	if err := task.Write(newPath, t); err != nil {
		return "", fmt.Errorf("writing task: %w", err)
	}

	if newPath != path {
		if err := os.Remove(path); err != nil {
			return "", fmt.Errorf("removing old file: %w", err)
		}
	}

	return newPath, nil
}

func (b *Board) selectTaskByID(id int) {
	for colIdx := range b.columns {
		for rowIdx, t := range b.columns[colIdx].tasks {
			if t.ID == id {
				b.activeCol = colIdx
				b.activeRow = rowIdx
				b.ensureVisible()
				return
			}
		}
	}
	b.clampRow()
}

// --- Wizard view methods ---

func (b *Board) viewCreateDialog() string {
	headerText := "Create task in " + b.createStatus
	if b.createIsEdit {
		headerText = fmt.Sprintf("Edit task #%d in %s", b.createEditID, b.createStatus)
	}
	header := lipgloss.NewStyle().Bold(true).Render(headerText)
	stepLabel := dimStyle.Render(fmt.Sprintf("  Step %d/%d: %s",
		b.createStep+1, stepCount, b.stepName()))

	var body string
	switch b.createStep {
	case stepTitle:
		body = b.viewCreateTitle()
	case stepBody:
		body = b.viewCreateBody()
	case stepPriority:
		body = b.viewCreatePriority()
	case stepTags:
		body = b.viewCreateTagsStep()
	}

	hint := b.createHint()

	content := header + stepLabel + "\n\n" + body + "\n\n" + dimStyle.Render(hint)
	return dialogStyle.Render(content)
}

func (b *Board) stepName() string {
	switch b.createStep {
	case stepTitle:
		return "Title"
	case stepBody:
		return "Body"
	case stepPriority:
		return "Priority"
	case stepTags:
		return "Tags"
	default:
		return ""
	}
}

func (b *Board) createHint() string {
	action := "create"
	if b.createIsEdit {
		action = "save"
	}

	switch b.createStep {
	case stepTitle:
		return fmt.Sprintf("tab:next  enter:%s  esc:cancel", action)
	case stepBody:
		return fmt.Sprintf("enter:newline  tab:next  shift+tab:back  ctrl+enter:%s  esc:cancel", action)
	case stepPriority:
		return fmt.Sprintf("↑/↓:select  tab:next  shift+tab:back  enter:%s  esc:cancel", action)
	case stepTags:
		return fmt.Sprintf("shift+tab:back  enter:%s  esc:cancel", action)
	default:
		return "esc:cancel"
	}
}

func (b *Board) viewCreateTitle() string {
	b.applyCreateInputLayout()
	return b.renderLabeledCreateInput("Title: ", b.createTitleInput.View())
}

func (b *Board) viewCreateBody() string {
	b.applyCreateInputLayout()
	return b.renderLabeledCreateInput("Body: ", b.createBodyInput.View())
}

func (b *Board) viewCreatePriority() string {
	label := lipgloss.NewStyle().Bold(true).Render("Priority:")
	var items []string
	for i, p := range b.cfg.Priorities {
		cursor := "  "
		if i == b.createPriority {
			cursor = "> "
		}
		pStyle, ok := priorityStyles[p]
		if !ok {
			pStyle = dimStyle
		}
		items = append(items, cursor+pStyle.Render(p))
	}
	return label + "\n" + strings.Join(items, "\n")
}

func (b *Board) viewCreateTagsStep() string {
	hint := dimStyle.Render("(comma-separated)")
	b.applyCreateInputLayout()
	return b.renderLabeledCreateInput("Tags: ", b.createTagsInput.View()) + "  " + hint
}

func (b *Board) createInputWidth(label string) int {
	width := b.width
	if width <= 0 {
		width = 120
	}

	labelWidth := lipgloss.Width(label)
	inputWidth := width/2 - labelWidth - createInputOverhead
	if inputWidth < 1 {
		inputWidth = 1
	}
	return inputWidth
}

func (b *Board) renderLabeledCreateInput(label, value string) string {
	value = strings.TrimRight(value, "\n")
	indent := strings.Repeat(" ", lipgloss.Width(label))
	labelStyle := lipgloss.NewStyle().Bold(true)

	lines := strings.Split(value, "\n")
	lines[0] = labelStyle.Render(label) + lines[0]
	for i := 1; i < len(lines); i++ {
		lines[i] = indent + lines[i]
	}

	return strings.Join(lines, "\n")
}
