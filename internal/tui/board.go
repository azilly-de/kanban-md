// Package tui implements an interactive terminal UI for kanban-md boards.
package tui

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/antopolskiy/kanban-md/internal/board"
	"github.com/antopolskiy/kanban-md/internal/config"
	"github.com/antopolskiy/kanban-md/internal/task"
)

// Board is the top-level bubbletea model.
type Board struct {
	cfg       *config.Config
	tasks     []*task.Task
	columns   []column
	activeCol int
	activeRow int
	view      view
	width     int
	height    int
	err       error
	// hideEmptyColumns controls whether status columns with zero visible tasks
	// are removed from the board view.
	hideEmptyColumns bool
	now              func() time.Time // clock for duration display; defaults to time.Now

	// Sort state.
	// Default sort is by priority (descending, so high priority at top).
	sortField   string
	sortReverse bool

	// Search/filter state.
	filterQuery string
	searchInput textinput.Model
	searchReady bool

	// Detail view.
	detailTask      *task.Task
	detailScrollOff int

	// Move view.
	moveStatuses []string
	moveCursor   int

	// Delete confirmation.
	deleteID    int
	deleteTitle string

	// Create wizard.
	createStatus      string // column where task will be created
	createStep        int    // current wizard step (0=title, 1=body, 2=priority, 3=tags)
	createPriority    int    // index into cfg.Priorities
	createIsEdit      bool
	createEditID      int
	createInputsReady bool
	createTitleInput  textinput.Model
	createBodyInput   textarea.Model
	createTagsInput   textinput.Model
}

// column groups tasks belonging to a single status.
type column struct {
	status    string
	tasks     []*task.Task
	scrollOff int // first visible row index
}

// NewBoard creates a new Board model from a config.
func NewBoard(cfg *config.Config) *Board {
	b := &Board{
		cfg:              cfg,
		now:              time.Now,
		hideEmptyColumns: cfg.TUI.HideEmptyColumns,
		sortField:        "priority",
		sortReverse:      true,
	}
	b.loadTasks()
	return b
}

// SetNow overrides the clock function used for duration display (for testing).
func (b *Board) SetNow(fn func() time.Time) {
	b.now = fn
}

// SetHideEmptyColumns controls whether empty status columns are shown.
func (b *Board) SetHideEmptyColumns(v bool) {
	b.hideEmptyColumns = v
	b.loadTasks()
}

// Init implements tea.Model.
func (b *Board) Init() tea.Cmd {
	return tickCmd()
}

// Update implements tea.Model.
func (b *Board) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return b.handleKey(msg)
	case tea.WindowSizeMsg:
		b.width = msg.Width
		b.height = msg.Height
		b.applyCreateInputLayout()
		return b, nil
	case ReloadMsg:
		b.loadTasks()
		b.refreshDetailTask()
		return b, nil
	case TickMsg:
		return b, tickCmd()
	case errMsg:
		b.err = msg.err
		return b, nil
	}
	return b, nil
}

// View implements tea.Model.
func (b *Board) View() tea.View {
	if b.width == 0 {
		return tea.NewView("Loading...")
	}

	var content string
	switch b.view {
	case viewDetail:
		content = b.viewDetail()
	case viewMove:
		content = b.viewMoveDialog()
	case viewConfirmDelete:
		content = b.viewDeleteConfirm()
	case viewHelp:
		content = b.viewHelp()
	case viewCreate:
		content = b.viewCreateDialog()
	case viewSearch:
		content = b.renderSearchBar()
	case viewDebug:
		content = b.viewDebugScreen()
	default:
		content = b.viewBoard()
	}
	v := tea.NewView(content)
	v.AltScreen = true
	return v
}

// loadTasks reads all tasks and organizes them into columns.
func (b *Board) loadTasks() {
	tasks, _, err := task.ReadAllLenient(b.cfg.TasksPath())
	if err != nil {
		b.err = err
		return
	}
	b.err = nil

	// Filter by search query.
	var filtered []*task.Task
	for _, t := range tasks {
		if !b.cfg.IsArchivedStatus(t.Status) && matchesFilter(t, b.filterQuery) {
			filtered = append(filtered, t)
		}
	}

	// Sort by ID first so that stable sort on field preserves ID order for ties.
	board.Sort(filtered, "id", false, b.cfg)
	// Sort by the active sort field.
	board.Sort(filtered, b.sortField, b.sortReverse, b.cfg)
	b.tasks = filtered

	// Build columns from board statuses (excludes archived).
	displayStatuses := b.cfg.BoardStatuses()
	if b.hideEmptyColumns {
		counts := make(map[string]int, len(displayStatuses))
		for _, t := range filtered {
			counts[t.Status]++
		}

		filteredStatuses := make([]string, 0, len(displayStatuses))
		for _, status := range displayStatuses {
			if counts[status] > 0 {
				filteredStatuses = append(filteredStatuses, status)
			}
		}

		// Keep all columns when the board has no visible tasks so empty boards
		// still render and allow creating new tasks.
		if len(filteredStatuses) > 0 {
			displayStatuses = filteredStatuses
		}
	}

	b.columns = make([]column, len(displayStatuses))
	for i, status := range displayStatuses {
		b.columns[i] = column{status: status}
	}

	for _, t := range filtered {
		for i := range b.columns {
			if b.columns[i].status == t.Status {
				b.columns[i].tasks = append(b.columns[i].tasks, t)
				break
			}
		}
	}

	b.clampRow()
}

// refreshDetailTask updates the detail view task pointer after a reload.
// If the task was deleted or moved to an archived status, it closes the detail view.
func (b *Board) refreshDetailTask() {
	if b.view != viewDetail || b.detailTask == nil {
		return
	}
	id := b.detailTask.ID
	for _, t := range b.tasks {
		if t.ID == id {
			b.detailTask = t
			return
		}
	}
	// Task no longer visible (deleted or archived) — close detail view.
	b.view = viewBoard
	b.detailTask = nil
	b.detailScrollOff = 0
}

func (b *Board) currentColumn() *column {
	if b.activeCol >= 0 && b.activeCol < len(b.columns) {
		return &b.columns[b.activeCol]
	}
	return nil
}

func (b *Board) selectedTask() *task.Task {
	col := b.currentColumn()
	if col == nil || len(col.tasks) == 0 {
		return nil
	}
	if b.activeRow >= 0 && b.activeRow < len(col.tasks) {
		return col.tasks[b.activeRow]
	}
	return nil
}

// moveNext moves the selected task to the next board status (excludes archived).
func (b *Board) moveNext() (tea.Model, tea.Cmd) {
	t := b.selectedTask()
	if t == nil {
		return b, nil
	}

	boardStatuses := b.cfg.BoardStatuses()
	idx := indexOf(boardStatuses, t.Status)
	if idx < 0 || idx >= len(boardStatuses)-1 {
		b.err = fmt.Errorf("task #%d is already at the last status", t.ID)
		return b, nil
	}

	return b.executeMove(boardStatuses[idx+1])
}

// movePrev moves the selected task to the previous board status (excludes archived).
func (b *Board) movePrev() (tea.Model, tea.Cmd) {
	t := b.selectedTask()
	if t == nil {
		return b, nil
	}

	boardStatuses := b.cfg.BoardStatuses()
	idx := indexOf(boardStatuses, t.Status)
	if idx <= 0 {
		b.err = fmt.Errorf("task #%d is already at the first status", t.ID)
		return b, nil
	}

	return b.executeMove(boardStatuses[idx-1])
}

// raisePriority increases the selected task's priority by one level.
func (b *Board) raisePriority() (tea.Model, tea.Cmd) {
	t := b.selectedTask()
	if t == nil {
		return b, nil
	}

	idx := b.cfg.PriorityIndex(t.Priority)
	if idx < 0 || idx >= len(b.cfg.Priorities)-1 {
		b.err = fmt.Errorf("task #%d is already at the highest priority", t.ID)
		return b, nil
	}

	return b.executePriorityChange(t, b.cfg.Priorities[idx+1])
}

// lowerPriority decreases the selected task's priority by one level.
func (b *Board) lowerPriority() (tea.Model, tea.Cmd) {
	t := b.selectedTask()
	if t == nil {
		return b, nil
	}

	idx := b.cfg.PriorityIndex(t.Priority)
	if idx <= 0 {
		b.err = fmt.Errorf("task #%d is already at the lowest priority", t.ID)
		return b, nil
	}

	return b.executePriorityChange(t, b.cfg.Priorities[idx-1])
}

func (b *Board) executePriorityChange(t *task.Task, newPriority string) (tea.Model, tea.Cmd) {
	oldPriority := t.Priority
	taskID := t.ID
	t.Priority = newPriority
	t.Updated = time.Now()

	if err := task.Write(t.File, t); err != nil {
		b.err = fmt.Errorf("updating priority for task #%d: %w", taskID, err)
		t.Priority = oldPriority // revert
		return b, nil
	}

	board.LogMutation(b.cfg.Dir(), "priority", taskID, oldPriority+" -> "+newPriority)
	b.loadTasks()

	// After re-sort, find the task at its new position and follow it.
	col := b.currentColumn()
	if col != nil {
		for i, ct := range col.tasks {
			if ct.ID == taskID {
				b.activeRow = i
				break
			}
		}
	}
	b.ensureVisible()
	return b, nil
}

// indexOf returns the index of item in slice, or -1.
func indexOf(slice []string, item string) int {
	for i, s := range slice {
		if s == item {
			return i
		}
	}
	return -1
}

func (b *Board) executeMove(targetStatus string) (tea.Model, tea.Cmd) {
	t := b.selectedTask()
	if t == nil {
		b.view = viewBoard
		return b, nil
	}

	params := board.MoveParams{
		ID:        t.ID,
		NewStatus: targetStatus,
	}

	// Auto-claim with hostname when moving to a require_claim status.
	if b.cfg.StatusRequiresClaim(targetStatus) {
		params.Claimant = tuiClaimant()
		params.SetClaim = true
	}

	_, err := board.Move(b.cfg, params, b.now())

	b.view = viewBoard
	b.loadTasks()
	if err != nil {
		b.err = fmt.Errorf("moving task #%d: %w", t.ID, err)
	}
	return b, nil
}

func (b *Board) executeDelete() (tea.Model, tea.Cmd) {
	_, err := board.Delete(b.cfg, b.deleteID, tuiClaimant(), b.now())

	b.view = viewBoard
	b.loadTasks()
	if err != nil {
		b.err = fmt.Errorf("deleting task #%d: %w", b.deleteID, err)
	}
	return b, nil
}

// WatchPaths returns the paths that should be watched for file changes.
func (b *Board) WatchPaths() []string {
	paths := []string{b.cfg.TasksPath()}
	if b.cfg.Dir() != b.cfg.TasksPath() {
		paths = append(paths, b.cfg.Dir())
	}
	return paths
}

// sortFields defines the cycle order for the `s` key in TUI.
var sortFields = []string{"priority", "created", "updated", "title"}

const (
	sortAsc  = "↑"
	sortDesc = "↓"
)

// tuiClaimant returns a claimant identifier for TUI operations.
// Uses the hostname to auto-claim tasks when require_claim is set,
// since the TUI is for interactive human use (not multi-agent coordination).
func tuiClaimant() string {
	host, err := os.Hostname()
	if err != nil || host == "" {
		return "tui"
	}
	return "tui@" + host
}

// matchesFilter checks whether a task matches the current search query.
// Queries starting with "#" search by task ID; others search by title (case-insensitive).
func matchesFilter(t *task.Task, query string) bool {
	if query == "" {
		return true
	}

	if strings.HasPrefix(query, "#") {
		rest := query[1:]
		exact := strings.HasSuffix(rest, " ")
		digits := strings.TrimSpace(rest)
		if digits == "" {
			return true
		}
		id := strconv.Itoa(t.ID)
		if exact {
			return id == digits
		}
		return strings.HasPrefix(id, digits)
	}

	needle := strings.TrimSpace(strings.ToLower(query))
	if needle == "" {
		return true
	}
	return strings.Contains(strings.ToLower(t.Title), needle)
}

// cycleSortField advances to the next field in sortFields.
func (b *Board) cycleSortField() {
	for i, f := range sortFields {
		if b.sortField == f {
			b.sortField = sortFields[(i+1)%len(sortFields)]
			return
		}
	}
	b.sortField = sortFields[0]
}

// reloadKeepingSelection reloads tasks while trying to preserve the current selection.
func (b *Board) reloadKeepingSelection() {
	savedID := -1
	if t := b.selectedTask(); t != nil {
		savedID = t.ID
	}
	b.loadTasks()
	if savedID >= 0 {
		b.selectTaskByID(savedID)
	}
}

// --- Messages ---

// ReloadMsg is sent by the file watcher to trigger a board refresh.
type ReloadMsg struct{}

type errMsg struct{ err error }

// TickMsg is sent periodically to refresh duration displays.
type TickMsg struct{}

func tickCmd() tea.Cmd {
	return tea.Tick(tickInterval, func(time.Time) tea.Msg { return TickMsg{} })
}
