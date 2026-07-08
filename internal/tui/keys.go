package tui

import (
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
)

func (b *Board) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Global keys.
	if key.Matches(msg, key.NewBinding(key.WithKeys("ctrl+c"))) {
		return b, tea.Quit
	}

	switch b.view {
	case viewBoard:
		return b.handleBoardKey(msg)
	case viewDetail:
		return b.handleDetailKey(msg)
	case viewMove:
		return b.handleMoveKey(msg)
	case viewConfirmDelete:
		return b.handleDeleteKey(msg)
	case viewHelp:
		return b.handleHelpKey(msg)
	case viewCreate:
		return b.handleCreateKey(msg)
	case viewDebug:
		return b.handleDebugKey(msg)
	case viewSearch:
		return b.handleSearchKey(msg)
	}

	return b, nil
}

func (b *Board) handleBoardKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", keyEsc:
		return b, tea.Quit
	case "?":
		b.view = viewHelp
	case "h", keyLeft, "l", keyRight, "j", keyDown, "k", keyUp:
		b.handleNavigation(msg.String())
	case keyEnter:
		b.handleEnter()
	case "n":
		return b.moveNext()
	case "p":
		return b.movePrev()
	case "+", "=":
		return b.raisePriority()
	case "-", "_":
		return b.lowerPriority()
	case "c":
		b.handleCreateStart()
	case "e":
		b.handleEditStart()
	case "d":
		b.handleDeleteStart()
	default:
		return b.handleBoardActionKey(msg)
	}
	return b, nil
}

func (b *Board) handleBoardActionKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "m":
		b.handleMoveStart()
	case "r":
		b.reloadKeepingSelection()
	case "s":
		b.cycleSortField()
		b.reloadKeepingSelection()
	case "S":
		b.sortReverse = !b.sortReverse
		b.reloadKeepingSelection()
	case "/":
		b.handleSearchStart()
	case "ctrl+d":
		b.view = viewDebug
	}
	return b, nil
}

func (b *Board) handleNavigation(k string) {
	switch k {
	case "h", keyLeft:
		if b.activeCol > 0 {
			b.activeCol--
			b.clampRow()
		}
	case "l", keyRight:
		if b.activeCol < len(b.columns)-1 {
			b.activeCol++
			b.clampRow()
		}
	case "j", keyDown:
		col := b.currentColumn()
		if col != nil && b.activeRow < len(col.tasks)-1 {
			b.activeRow++
			b.ensureVisible()
		}
	case "k", keyUp:
		if b.activeRow > 0 {
			b.activeRow--
			b.ensureVisible()
		}
	}
}

func (b *Board) handleEnter() {
	if t := b.selectedTask(); t != nil {
		b.detailTask = t
		b.detailScrollOff = 0
		b.view = viewDetail
	}
}

func (b *Board) handleMoveStart() {
	if t := b.selectedTask(); t != nil {
		b.moveStatuses = b.cfg.StatusNames()
		b.moveCursor = b.cfg.StatusIndex(t.Status)
		if b.moveCursor < 0 {
			b.moveCursor = 0
		}
		b.view = viewMove
	}
}

func (b *Board) handleDeleteStart() {
	if t := b.selectedTask(); t != nil {
		b.deleteID = t.ID
		b.deleteTitle = t.Title
		b.view = viewConfirmDelete
	}
}

func (b *Board) handleDetailKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", keyEsc, "backspace":
		b.view = viewBoard
		b.detailTask = nil
		b.detailScrollOff = 0
	case "j", keyDown:
		b.detailScrollOff++
	case "k", keyUp:
		if b.detailScrollOff > 0 {
			b.detailScrollOff--
		}
	case "g":
		b.detailScrollOff = 0
	case "G":
		// Set to large value; viewDetail will clamp it.
		b.detailScrollOff = maxScrollOff
	}
	return b, nil
}

func (b *Board) handleMoveKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case keyEsc, "q":
		b.view = viewBoard
	case "j", keyDown:
		if b.moveCursor < len(b.moveStatuses)-1 {
			b.moveCursor++
		}
	case "k", keyUp:
		if b.moveCursor > 0 {
			b.moveCursor--
		}
	case keyEnter:
		return b.executeMove(b.moveStatuses[b.moveCursor])
	}
	return b, nil
}

func (b *Board) handleDeleteKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y", "Y":
		return b.executeDelete()
	case "n", "N", keyEsc, "q":
		b.view = viewBoard
	}
	return b, nil
}

func (b *Board) handleHelpKey(_ tea.KeyMsg) (tea.Model, tea.Cmd) {
	b.view = viewBoard
	return b, nil
}

func (b *Board) handleSearchStart() {
	if !b.searchReady {
		b.searchInput = textinput.New()
		b.searchInput.Prompt = "/"
		b.searchInput.Placeholder = "search by title, or #12 for exact ID match"
		b.searchReady = true
	}
	b.searchInput.SetValue(b.filterQuery)
	b.searchInput.Focus()
	b.view = viewSearch
}

func (b *Board) handleSearchKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case keyEsc:
		b.filterQuery = ""
		b.searchInput.SetValue("")
		b.searchInput.Blur()
		b.view = viewBoard
		b.loadTasks()
	case keyEnter:
		b.filterQuery = b.searchInput.Value()
		b.searchInput.Blur()
		b.view = viewBoard
		b.loadTasks()
	default:
		var cmd tea.Cmd
		b.searchInput, cmd = b.searchInput.Update(msg)
		b.filterQuery = b.searchInput.Value()
		b.loadTasks()
		return b, cmd
	}
	return b, nil
}

func (b *Board) handleDebugKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case keyEsc, "q", "ctrl+d":
		b.view = viewBoard
	}
	return b, nil
}
