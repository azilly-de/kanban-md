package tui

import (
	"strconv"
	"time"

	"charm.land/lipgloss/v2"
)

// view represents the current screen state.
type view int

const (
	viewBoard view = iota
	viewDetail
	viewMove
	viewConfirmDelete
	viewHelp
	viewCreate
	viewDebug
	viewSearch
)

// Key and layout constants.
const (
	keyEsc      = "esc"
	keyLeft     = "left"
	keyRight    = "right"
	keyDown     = "down"
	keyUp       = "up"
	keyEnter    = "enter"
	keyShiftTab = "shift+tab"
	keyHome     = "home"
	keyEnd      = "end"

	tagMaxFraction = 2 // tags get at most 1/N of card width
	boardChrome    = 2 // blank line + status bar below the column area
	errorChrome    = 1 // extra line when error toast is displayed
	maxScrollOff   = 1<<31 - 1
	// noLineLimit is a sentinel passed to wrapTitle to allow unlimited lines.
	noLineLimit          = 1<<31 - 1
	tickInterval         = 30 * time.Second // how often durations refresh
	createInputOverhead  = 6                // dialogPadX*2 + border(2)
	createBodyInputLines = 6                // fixed visible lines in create textarea

	// Create wizard steps.
	stepTitle    = 0
	stepBody     = 1
	stepPriority = 2
	stepTags     = 3
	stepCount    = 4
)

// --- Styles ---

var (
	columnHeaderStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("252")).
				Background(lipgloss.Color("236")).
				Padding(0, 1)

	activeColumnHeaderStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("230")).
				Background(lipgloss.Color("62")).
				Padding(0, 1)

	cardStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("240")).
			Padding(0, 1).
			MarginBottom(0)

	activeCardStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("62")).
			Padding(0, 1).
			MarginBottom(0)

	blockedCardStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("196")).
				Padding(0, 1).
				MarginBottom(0)

	statusBarStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Bold(true)

	priorityStyles = map[string]lipgloss.Style{
		"critical": lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true),
		"high":     lipgloss.NewStyle().Foreground(lipgloss.Color("208")),
		"medium":   lipgloss.NewStyle().Foreground(lipgloss.Color("226")),
		"low":      lipgloss.NewStyle().Foreground(lipgloss.Color("242")),
	}

	dimStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))

	claimStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("44")).Bold(true)

	detailLabelStyle = lipgloss.NewStyle().Bold(true).Width(14)

	dialogPadY = 1
	dialogPadX = 2

	dialogStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("62")).
			Padding(dialogPadY, dialogPadX)
)

// ageStyle returns a lipgloss style for the duration label based on the
// configured age thresholds. Thresholds are walked in reverse order (longest
// first) so the first match wins.
func (b *Board) ageStyle(d time.Duration) lipgloss.Style {
	thresholds := b.cfg.AgeThresholdsDuration()
	// Walk backwards: pick the highest threshold that the duration exceeds.
	for i := len(thresholds) - 1; i >= 0; i-- {
		if d >= thresholds[i].After {
			return lipgloss.NewStyle().Foreground(lipgloss.Color(thresholds[i].Color))
		}
	}
	return dimStyle
}

// humanDuration formats a duration as a compact human-readable string.
// Examples: "<1m", "5m", "2h", "3d", "2w", "3mo", "1y".
func humanDuration(d time.Duration) string {
	const (
		day   = 24 * time.Hour
		week  = 7 * day
		month = 30 * day
		year  = 365 * day
	)

	switch {
	case d < time.Minute:
		return "<1m"
	case d < time.Hour:
		return strconv.Itoa(int(d.Minutes())) + "m"
	case d < day:
		return strconv.Itoa(int(d.Hours())) + "h"
	case d < week:
		return strconv.Itoa(int(d/day)) + "d"
	case d < month:
		return strconv.Itoa(int(d/week)) + "w"
	case d < year:
		return strconv.Itoa(int(d/month)) + "mo"
	default:
		return strconv.Itoa(int(d/year)) + "y"
	}
}
