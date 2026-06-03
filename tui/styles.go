package tui

import "github.com/charmbracelet/lipgloss"

const (
	purple   = "#7C3AED"
	darkBg   = "#1A1B26"
	softGray = "#A1A1AA"
	green    = "#22C55E"
	red      = "#EF4444"
	yellow   = "#F59E0B"
	cyan     = "#06B6D4"
	white    = "#E4E4E7"
	dim      = "#3F3F46"
)

var (
	appStyle = lipgloss.NewStyle().
		Padding(1, 3).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(purple)).Render

	bannerStyle = lipgloss.NewStyle().
			Align(lipgloss.Center).
			Width(46).
			Render

	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color(purple)).
			Render

	subtitleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(softGray)).
			Render

	menuItemStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(white)).
			PaddingLeft(2).
			Render

	selectedMenuItemStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color(white)).
				Background(lipgloss.Color(purple)).
				PaddingLeft(1).
				PaddingRight(1).
				Bold(true).
				Render

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(softGray)).
			Render

	footerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(dim)).
			Render

	infoStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(cyan)).
			Render

	successStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(green)).
			Bold(true).
			Render

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(red)).
			Bold(true).
			Render

	warnStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(yellow)).
			Bold(true).
			Render

	promptStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(purple)).
			Bold(true).
			Render

	inputTextStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(white)).
			Render

	inputPlaceholderStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color(dim)).
				Render

	outputStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(white)).
			PaddingLeft(2).
			Render

	separator = lipgloss.NewStyle().
			Foreground(lipgloss.Color(dim)).
			Render("────────────────────────────────────────────")

	blinkingCursor = lipgloss.NewStyle().
			Foreground(lipgloss.Color(purple)).
			Render

	spinnerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(purple)).
			Bold(true)
)
