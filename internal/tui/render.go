package tui

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/glamour"

	"github.com/antopolskiy/kanban-md/internal/task"
)

// intraWordHyphen matches a hyphen between two word characters (inside compound
// words like "chunk-index-eval"), but not markdown syntax like "- list item".
var intraWordHyphen = regexp.MustCompile(`(\w)-(\w)`) //nolint:gochecknoglobals // compiled regex

// nonBreakingHyphen (U+2011) looks identical to a regular hyphen but is not
// treated as a line-break opportunity by word-wrap algorithms.
const nonBreakingHyphen = "\u2011"

func (b *Board) viewBoard() string {
	if len(b.columns) == 0 {
		return "No statuses configured."
	}

	// Calculate column width.
	colWidth := b.columnWidth()

	// Render columns.
	renderedCols := make([]string, len(b.columns))
	for i, col := range b.columns {
		renderedCols[i] = b.renderColumn(i, col, colWidth)
	}

	boardView := lipgloss.JoinHorizontal(lipgloss.Top, renderedCols...)

	// Ensure the board view fits within the available height. At very small
	// terminal sizes, a single card can exceed the budget. Clamp from the
	// bottom (keeping headers at the top) and pad if needed.
	targetHeight := b.height - b.chromeHeight()
	if targetHeight > 0 {
		actual := strings.Count(boardView, "\n") + 1
		if actual > targetHeight {
			viewLines := strings.SplitN(boardView, "\n", targetHeight+1)
			boardView = strings.Join(viewLines[:targetHeight], "\n")
		} else if actual < targetHeight {
			boardView += strings.Repeat("\n", targetHeight-actual)
		}
	}

	statusBar := b.renderStatusBar()

	return lipgloss.JoinVertical(lipgloss.Left, boardView, "", statusBar)
}

func (b *Board) columnWidth() int {
	if b.width == 0 || len(b.columns) == 0 {
		return 30 //nolint:mnd // default column width
	}
	// Total rendered width = w * numColumns (JoinHorizontal adds no gaps).
	w := b.width / len(b.columns)
	const maxColWidth = 50
	const minColWidth = 8 // card chrome (4) + minimum content (4)
	if w > maxColWidth {
		w = maxColWidth
	}
	if w < minColWidth {
		w = minColWidth
	}
	return w
}

func (b *Board) renderColumn(colIdx int, col column, width int) string {
	// Header.
	headerText := fmt.Sprintf("%s (%d)", col.status, len(col.tasks))
	wip := b.cfg.WIPLimit(col.status)
	if wip > 0 {
		headerText = fmt.Sprintf("%s (%d/%d)", col.status, len(col.tasks), wip)
	}
	// Truncate to fit within padding (1 left + 1 right).
	const headerPad = 2
	headerText = truncate(headerText, width-headerPad)

	var header string
	if colIdx == b.activeCol {
		header = activeColumnHeaderStyle.Width(width).Render(headerText)
	} else {
		header = columnHeaderStyle.Width(width).Render(headerText)
	}

	// Determine visible card range.
	maxVis := b.visibleCardsForColumn(&col, width)
	start := col.scrollOff
	end := start + maxVis
	if end > len(col.tasks) {
		end = len(col.tasks)
	}
	if start > len(col.tasks) {
		start = len(col.tasks)
	}

	parts := []string{header}

	// Show "↑ N more" indicator if scrolled down.
	if start > 0 {
		indicator := fmt.Sprintf("  ↑ %d more", start)
		parts = append(parts, dimStyle.Width(width).Render(truncate(indicator, width)))
	}

	// Render visible cards.
	if len(col.tasks) == 0 {
		parts = append(parts, dimStyle.Width(width).Render("  (empty)"))
	} else {
		for rowIdx := start; rowIdx < end; rowIdx++ {
			t := col.tasks[rowIdx]
			active := colIdx == b.activeCol && rowIdx == b.activeRow
			parts = append(parts, b.renderCard(t, active, width))
		}
	}

	// Show "↓ N more" indicator if more cards below.
	if end < len(col.tasks) {
		remaining := len(col.tasks) - end
		indicator := fmt.Sprintf("  ↓ %d more", remaining)
		parts = append(parts, dimStyle.Width(width).Render(truncate(indicator, width)))
	}

	return lipgloss.JoinVertical(lipgloss.Left, parts...)
}

func (b *Board) renderCard(t *task.Task, active bool, width int) string {
	contentLines := b.cardContentLines(t, width)
	content := strings.Join(contentLines, "\n")

	// Pick style.
	style := cardStyle
	if t.Blocked {
		style = blockedCardStyle
	}
	if active {
		style = activeCardStyle
	}

	return style.Width(width).Render(content)
}

func (b *Board) cardHeight(t *task.Task, width int) int {
	contentLines := b.cardContentLines(t, width)
	return len(contentLines) + 2 //nolint:mnd // top and bottom borders
}

func (b *Board) cardContentLines(t *task.Task, width int) []string {
	// Card content.
	const cardChrome = 4 // border (2) + padding (2)
	cardWidth := width - cardChrome
	if cardWidth < 1 {
		cardWidth = 1
	}

	titleLines := b.cfg.TitleLines()
	idStr := dimStyle.Render("#" + strconv.Itoa(t.ID))
	idLen := len(strconv.Itoa(t.ID)) + 1    // "#" + digits
	firstLineWidth := cardWidth - idLen - 1 // space after id
	if firstLineWidth < 1 {
		firstLineWidth = 1
	}

	var contentLines []string
	if titleLines == 1 {
		title := truncate(t.Title, firstLineWidth)
		contentLines = append(contentLines, idStr+" "+title)
	} else {
		wrapped := wrapTitle2(t.Title, firstLineWidth, cardWidth, titleLines)
		contentLines = append(contentLines, idStr+" "+wrapped[0])
		for i := 1; i < len(wrapped); i++ {
			contentLines = append(contentLines, wrapped[i])
		}
	}

	// Priority + tags line.
	var details []string
	pStyle, ok := priorityStyles[t.Priority]
	if !ok {
		pStyle = dimStyle
	}
	details = append(details, pStyle.Render(t.Priority))

	if len(t.Tags) > 0 {
		tagStr := strings.Join(t.Tags, ",")
		tagMaxLen := cardWidth / tagMaxFraction
		if len(tagStr) > tagMaxLen {
			switch {
			case tagMaxLen > 3: //nolint:mnd // room for "..."
				tagStr = tagStr[:tagMaxLen-3] + "..."
			case tagMaxLen > 0:
				tagStr = tagStr[:tagMaxLen]
			default:
				tagStr = ""
			}
		}
		if tagStr != "" {
			details = append(details, dimStyle.Render(tagStr))
		}
	}

	if t.Due != nil {
		details = append(details, dimStyle.Render("due:"+t.Due.String()))
	}

	if b.cfg.StatusShowDuration(t.Status) {
		ageDur := b.now().Sub(t.Updated)
		age := humanDuration(ageDur)
		details = append(details, b.ageStyle(ageDur).Render(age))
	}

	contentLines = append(contentLines, strings.Join(details, " "))

	// Claim info on a dedicated line only for claimed tasks.
	if t.ClaimedBy != "" {
		contentLines = append(contentLines, claimStyle.Render("@"+t.ClaimedBy))
	}

	return contentLines
}

// wrapTitle2 splits a title across maxLines lines with different widths:
// firstWidth for the first line (shares space with the ID prefix),
// restWidth for continuation lines (uses full card width).
func wrapTitle2(title string, firstWidth, restWidth, maxLines int) []string {
	if maxLines < 1 {
		maxLines = 1
	}
	if lipgloss.Width(title) <= firstWidth || maxLines == 1 {
		return []string{truncate(title, firstWidth)}
	}

	words := strings.Fields(title)
	lines := make([]string, 0, wrapLinesCap(maxLines))
	var current strings.Builder

	for i, word := range words {
		lineWidth := restWidth
		if len(lines) == 0 {
			lineWidth = firstWidth
		}

		if current.Len() == 0 {
			current.WriteString(word)
			continue
		}
		if lipgloss.Width(current.String())+1+lipgloss.Width(word) <= lineWidth {
			current.WriteByte(' ')
			current.WriteString(word)
		} else {
			lines = append(lines, truncate(current.String(), lineWidth))
			current.Reset()
			current.WriteString(word)
			if len(lines) == maxLines-1 {
				// Last line: append all remaining words.
				for _, w := range words[i+1:] {
					current.WriteByte(' ')
					current.WriteString(w)
				}
				break
			}
		}
	}
	if current.Len() > 0 {
		w := restWidth
		if len(lines) == 0 {
			w = firstWidth
		}
		lines = append(lines, truncate(current.String(), w))
	}
	return lines
}

// wrapTitle splits a title across maxLines lines, word-wrapping at word
// boundaries. Each line is at most maxWidth characters.
func wrapTitle(title string, maxWidth, maxLines int) []string {
	if maxLines < 1 {
		maxLines = 1
	}
	if lipgloss.Width(title) <= maxWidth || maxLines == 1 {
		return []string{truncate(title, maxWidth)}
	}

	words := strings.Fields(title)
	lines := make([]string, 0, wrapLinesCap(maxLines))
	var current strings.Builder

	for i, word := range words {
		if current.Len() == 0 {
			current.WriteString(word)
			continue
		}
		if lipgloss.Width(current.String())+1+lipgloss.Width(word) <= maxWidth {
			current.WriteByte(' ')
			current.WriteString(word)
		} else {
			lines = append(lines, truncate(current.String(), maxWidth))
			current.Reset()
			current.WriteString(word)
			if len(lines) == maxLines-1 {
				// Last line: append all remaining words.
				for _, w := range words[i+1:] {
					current.WriteByte(' ')
					current.WriteString(w)
				}
				break
			}
		}
	}
	if current.Len() > 0 {
		lines = append(lines, truncate(current.String(), maxWidth))
	}
	return lines
}

func wrapLinesCap(maxLines int) int {
	const defaultCap = 8
	const maxCap = 64

	switch {
	case maxLines < 1:
		return 1
	case maxLines < defaultCap:
		return maxLines
	case maxLines > maxCap:
		return defaultCap
	default:
		return defaultCap
	}
}

func (b *Board) renderStatusBar() string {
	total := len(b.tasks)

	// Sort indicator.
	sortArrow := sortDesc
	if !b.sortReverse {
		sortArrow = sortAsc
	}
	sortInfo := fmt.Sprintf("s:%s%s", b.sortField, sortArrow)

	// Filter indicator.
	var parts []string
	parts = append(parts, sortInfo)
	if b.filterQuery != "" {
		parts = append(parts, `filter:"`+b.filterQuery+`"`)
	}
	info := strings.Join(parts, "  ")

	status := fmt.Sprintf(" %s | %s | %d tasks | s:sort S:reverse /:search ?:help q:quit",
		b.cfg.Board.Name, info, total)
	status = truncate(status, b.width)

	if b.err != nil {
		errStr := errorStyle.Render(truncate("Error: "+b.err.Error(), b.width))
		return errStr + "\n" + statusBarStyle.Render(status)
	}

	return statusBarStyle.Render(status)
}

func (b *Board) renderSearchBar() string {
	content := lipgloss.NewStyle().Bold(true).Render("Search") + "\n\n" +
		b.searchInput.View() + "\n\n" +
		dimStyle.Render("enter:keep filter  esc:clear filter")

	return dialogStyle.Render(content)
}

func (b *Board) viewDetail() string {
	t := b.detailTask
	if t == nil {
		return "No task selected."
	}

	lines := detailLines(t, b.width)

	// Reserve space for the blank separator line and the fixed status hint.
	viewHeight := b.height - 2 //nolint:mnd // 2 = blank line + hint line
	if viewHeight < 1 {
		viewHeight = len(lines)
	}

	// Build the status hint (always visible at bottom).
	hint := "q/esc:back"
	if len(lines) > viewHeight {
		hint += "  j/k:scroll  g/G:top/bottom"
	}

	// Apply viewport scrolling and clamp stored offset so subsequent key
	// presses start from the correct position (prevents overshoot past end).
	off := b.detailScrollOff
	maxOff := len(lines) - viewHeight
	if maxOff < 0 {
		maxOff = 0
	}
	if off > maxOff {
		off = maxOff
		b.detailScrollOff = off
	}

	end := off + viewHeight
	if end > len(lines) {
		end = len(lines)
	}

	return strings.Join(lines[off:end], "\n") + "\n\n" + dimStyle.Render(hint)
}

func detailLines(t *task.Task, width int) []string {
	var lines []string
	header := fmt.Sprintf("Task #%d: %s", t.ID, t.Title)
	// Word-wrap the header so long titles fit within the available terminal width.
	boldStyle := lipgloss.NewStyle().Bold(true)
	for _, l := range wrapTitle(header, width, noLineLimit) {
		lines = append(lines, boldStyle.Render(l))
	}
	// Separator: as wide as the header, capped at terminal width.
	sepWidth := lipgloss.Width(header)
	if sepWidth > width {
		sepWidth = width
	}
	lines = append(lines, strings.Repeat("─", sepWidth))
	lines = append(lines, "")
	lines = append(lines, detailLabelStyle.Render("Status:")+"  "+t.Status)
	lines = append(lines, detailLabelStyle.Render("Priority:")+"  "+t.Priority)
	lines = append(lines, detailMetadataLines(t)...)
	lines = append(lines, detailTimestampLines(t)...)
	if t.Blocked {
		lines = append(lines, "")
		lines = append(lines, errorStyle.Render("BLOCKED: "+t.BlockReason))
	}
	if t.Body != "" {
		lines = append(lines, "")
		body := unescapeBody(t.Body)
		rendered := renderMarkdown(body, width)
		lines = append(lines, strings.Split(rendered, "\n")...)
	}
	return lines
}

// renderMarkdown renders body text as terminal-friendly markdown using glamour.
// Single newlines are preserved as hard line breaks via WithPreservedNewLines.
// Intra-word hyphens are temporarily replaced with non-breaking hyphens to
// prevent glamour's word wrapper from creating short orphan line fragments.
func renderMarkdown(body string, width int) string {
	// Pre-process: protect intra-word hyphens from line breaking.
	body = intraWordHyphen.ReplaceAllString(body, "${1}"+nonBreakingHyphen+"${2}")

	r, err := glamour.NewTermRenderer(
		glamour.WithStandardStyle("dark"),
		glamour.WithWordWrap(width),
		glamour.WithPreservedNewLines(),
	)
	if err != nil {
		return lipgloss.NewStyle().Width(width).Render(body)
	}
	out, err := r.Render(body)
	if err != nil {
		return lipgloss.NewStyle().Width(width).Render(body)
	}

	// Post-process: restore regular hyphens.
	out = strings.ReplaceAll(out, nonBreakingHyphen, "-")

	return strings.TrimRight(out, "\n")
}

// unescapeBody replaces literal escape sequences in body text with their
// corresponding whitespace characters. This handles bodies set via CLI flags
// where \n and \t are passed as literal two-character sequences.
func unescapeBody(s string) string {
	r := strings.NewReplacer(
		`\n`, "\n",
		`\t`, "\t",
		`\r`, "",
		`\\`, `\`,
	)
	return r.Replace(s)
}

// detailMetadataLines renders optional metadata fields (class, assignee, tags, relations, etc.).
func detailMetadataLines(t *task.Task) []string {
	var lines []string
	if t.Class != "" {
		lines = append(lines, detailLabelStyle.Render("Class:")+"  "+t.Class)
	}
	if t.Assignee != "" {
		lines = append(lines, detailLabelStyle.Render("Assignee:")+"  "+t.Assignee)
	}
	if len(t.Tags) > 0 {
		lines = append(lines, detailLabelStyle.Render("Tags:")+"  "+strings.Join(t.Tags, ", "))
	}
	if t.Parent != nil {
		lines = append(lines, detailLabelStyle.Render("Parent:")+"  #"+strconv.Itoa(*t.Parent))
	}
	if len(t.DependsOn) > 0 {
		deps := make([]string, len(t.DependsOn))
		for i, d := range t.DependsOn {
			deps[i] = "#" + strconv.Itoa(d)
		}
		lines = append(lines, detailLabelStyle.Render("Depends on:")+"  "+strings.Join(deps, ", "))
	}
	if t.Due != nil {
		lines = append(lines, detailLabelStyle.Render("Due:")+"  "+t.Due.String())
	}
	if t.Estimate != "" {
		lines = append(lines, detailLabelStyle.Render("Estimate:")+"  "+t.Estimate)
	}
	return lines
}

// detailTimestampLines renders timestamps and claim info.
func detailTimestampLines(t *task.Task) []string {
	const timeFmt = "2006-01-02 15:04"
	lines := []string{
		detailLabelStyle.Render("Created:") + "  " + t.Created.Format(timeFmt),
		detailLabelStyle.Render("Updated:") + "  " + t.Updated.Format(timeFmt),
	}
	if t.ClaimedBy != "" {
		lines = append(lines, detailLabelStyle.Render("Claimed:")+"  "+claimStyle.Render(t.ClaimedBy))
	}
	if t.ClaimedAt != nil {
		lines = append(lines, detailLabelStyle.Render("Claimed at:")+"  "+t.ClaimedAt.Format(timeFmt))
	}
	if t.Started != nil {
		lines = append(lines, detailLabelStyle.Render("Started:")+"  "+t.Started.Format(timeFmt))
	}
	if t.Completed != nil {
		lines = append(lines, detailLabelStyle.Render("Completed:")+"  "+t.Completed.Format(timeFmt))
	}
	if t.Started != nil && t.Completed != nil {
		lines = append(lines, detailLabelStyle.Render("Duration:")+"  "+humanDuration(t.Completed.Sub(*t.Started)))
	}
	return lines
}

func (b *Board) viewMoveDialog() string {
	t := b.selectedTask()
	title := "Move task"
	if t != nil {
		title = fmt.Sprintf("Move #%d to:", t.ID)
	}

	var items []string
	for i, s := range b.moveStatuses {
		cursor := "  "
		if i == b.moveCursor {
			cursor = "> "
		}
		line := cursor + s
		if t != nil && s == t.Status {
			line += " (current)"
		}
		items = append(items, line)
	}

	content := lipgloss.NewStyle().Bold(true).Render(title) + "\n\n" +
		strings.Join(items, "\n") + "\n\n" +
		dimStyle.Render("enter:select  esc:cancel")

	return dialogStyle.Render(content)
}

func (b *Board) viewDeleteConfirm() string {
	content := errorStyle.Render("Delete task?") + "\n\n" +
		fmt.Sprintf("  #%d: %s", b.deleteID, b.deleteTitle) + "\n\n" +
		dimStyle.Render("y:yes  n:no")

	return dialogStyle.Render(content)
}

func (b *Board) viewHelp() string {
	help := []struct{ key, desc string }{
		{"←/h", "Move to left column"},
		{"→/l", "Move to right column"},
		{"↓/j", "Move cursor down"},
		{"↑/k", "Move cursor up"},
		{"enter", "Show task detail"},
		{"c", "Create new task in column"},
		{"e", "Edit selected task (same flow as create)"},
		{"m", "Move task (status picker)"},
		{"n", "Move task to next status"},
		{"p", "Move task to previous status"},
		{"+/=", "Raise task priority"},
		{"-/_", "Lower task priority"},
		{"d", "Delete task"},
		{"r", "Refresh board"},
		{"s", "Cycle sort field"},
		{"S", "Toggle sort direction"},
		{"/", "Search by title, or by ID with #12 (trailing space = exact)"},
		{"?", "Show this help"},
		{"esc/q", "Quit"},
		{"ctrl+c", "Force quit"},
	}

	var lines []string
	lines = append(lines, lipgloss.NewStyle().Bold(true).Render("Keyboard Shortcuts"))
	lines = append(lines, "")

	for _, h := range help {
		keyStyle := lipgloss.NewStyle().Bold(true).Width(12) //nolint:mnd // key column width
		lines = append(lines, keyStyle.Render(h.key)+"  "+h.desc)
	}

	lines = append(lines, "")
	lines = append(lines, dimStyle.Render("Press any key to close"))

	return dialogStyle.Render(strings.Join(lines, "\n"))
}

func (b *Board) viewDebugScreen() string {
	labelStyle := lipgloss.NewStyle().Bold(true).Width(16) //nolint:mnd // debug label width
	var lines []string

	lines = append(lines, lipgloss.NewStyle().Bold(true).Render("Debug Info"))
	lines = append(lines, "")
	lines = append(lines, labelStyle.Render("Terminal:")+"  "+
		strconv.Itoa(b.width)+"x"+strconv.Itoa(b.height))
	lines = append(lines, labelStyle.Render("Active col:")+"  "+
		strconv.Itoa(b.activeCol))
	lines = append(lines, labelStyle.Render("Active row:")+"  "+
		strconv.Itoa(b.activeRow))
	lines = append(lines, labelStyle.Render("Columns:")+"  "+
		strconv.Itoa(len(b.columns)))
	lines = append(lines, labelStyle.Render("Total tasks:")+"  "+
		strconv.Itoa(len(b.tasks)))

	col := b.currentColumn()
	if col != nil {
		lines = append(lines, labelStyle.Render("Column:")+"  "+col.status)
		lines = append(lines, labelStyle.Render("Col tasks:")+"  "+
			strconv.Itoa(len(col.tasks)))
		lines = append(lines, labelStyle.Render("Scroll off:")+"  "+
			strconv.Itoa(col.scrollOff))
	}

	if t := b.selectedTask(); t != nil {
		lines = append(lines, labelStyle.Render("Selected:")+"  #"+
			strconv.Itoa(t.ID)+" "+t.Title)
	}

	lines = append(lines, "")
	lines = append(lines, dimStyle.Render("ctrl+d/esc/q: close"))

	return dialogStyle.Render(strings.Join(lines, "\n"))
}

func truncate(s string, maxLen int) string {
	if maxLen < 4 { //nolint:mnd // minimum length for truncation
		maxLen = 4
	}
	if lipgloss.Width(s) <= maxLen {
		return s
	}
	// Slice by runes to avoid breaking multi-byte UTF-8 characters.
	runes := []rune(s)
	target := maxLen - 3 //nolint:mnd // room for "..."
	if target > len(runes) {
		target = len(runes)
	}
	// Trim runes from the end until the display width fits.
	for target > 0 && lipgloss.Width(string(runes[:target])) > maxLen-3 {
		target--
	}
	return string(runes[:target]) + "..."
}
