package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m model) header() string {
	return bannerStyle(
		lipgloss.JoinVertical(lipgloss.Center,
			titleStyle("AYU-HAKER • DOCKWARDEN"),
			subtitleStyle("Docker DevOps Terminal UI"),
		),
	)
}

func (m model) footer() string {
	return footerStyle("↑↓ navigate • enter select • esc back • q quit")
}

func (m model) border(content string) string {
	return appStyle(content)
}

func (m model) menuView() string {
	var b strings.Builder

	b.WriteString(m.header())
	b.WriteString("\n\n")
	b.WriteString(separator)
	b.WriteString("\n\n")

	for i, choice := range m.choices {
		if i == m.cursor {
			rendered := selectedMenuItemStyle(fmt.Sprintf("  %s", choice))
			b.WriteString("  " + rendered)
		} else {
			rendered := menuItemStyle(fmt.Sprintf("  %s", choice))
			b.WriteString(rendered)
		}
		b.WriteString("\n\n")
	}

	b.WriteString(separator)
	b.WriteString("\n\n")
	b.WriteString(m.footer())

	return m.border(b.String())
}

func (m model) inputView(prompt string) string {
	var b strings.Builder

	b.WriteString(m.header())
	b.WriteString("\n\n")
	b.WriteString(separator)
	b.WriteString("\n\n")

	b.WriteString(promptStyle("? "))
	b.WriteString(helpStyle(prompt))
	b.WriteString("\n\n")

	input := string(m.textInput)
	cursor := blinkingCursor("█")
	if input == "" {
		b.WriteString(inputPlaceholderStyle("  type here...") + " " + cursor)
	} else {
		b.WriteString("  " + inputTextStyle(input) + " " + cursor)
	}

	b.WriteString("\n\n")
	b.WriteString(separator)
	b.WriteString("\n\n")
	b.WriteString(footerStyle("enter confirm • esc back • q quit"))

	return m.border(b.String())
}

func (m model) confirmView() string {
	var b strings.Builder

	b.WriteString(m.header())
	b.WriteString("\n\n")
	b.WriteString(separator)
	b.WriteString("\n\n")

	b.WriteString(warnStyle("⚠  DESTRUCTIVE ACTION"))
	b.WriteString("\n\n")
	b.WriteString(outputStyle(
		fmt.Sprintf("This will remove ALL Docker resources for\nproject '%s':",
			m.projectName),
	))
	b.WriteString("\n  ")
	b.WriteString(outputStyle("• containers"))
	b.WriteString("\n  ")
	b.WriteString(outputStyle("• images"))
	b.WriteString("\n  ")
	b.WriteString(outputStyle("• volumes"))
	b.WriteString("\n\n")

	dryRunLabel := "○"
	if m.dryRun {
		dryRunLabel = "●"
	}
	b.WriteString(outputStyle(fmt.Sprintf("  %s Dry-run (no actual changes)", dryRunLabel)))
	b.WriteString("\n\n")

	b.WriteString("  " + selectedMenuItemStyle("  Yes, clean everything  "))
	b.WriteString("\n\n")

	b.WriteString(separator)
	b.WriteString("\n\n")
	b.WriteString(footerStyle("y confirm • n/esc cancel • d toggle dry-run"))

	return m.border(b.String())
}

func (m model) runningView() string {
	var b strings.Builder

	b.WriteString(m.header())
	b.WriteString("\n\n")
	b.WriteString(separator)
	b.WriteString("\n\n")

	spinnerFrame := ""
	if m.spinnerIdx < len(spinnerFrames) {
		spinnerFrame = spinnerFrames[m.spinnerIdx]
	}

	actionLabel := ""
	switch m.action {
	case actionBuild:
		actionLabel = "Building Docker image..."
	case actionCompose:
		actionLabel = "Starting Docker Compose..."
	case actionClean:
		actionLabel = "Cleaning project resources..."
	case actionList:
		actionLabel = "Listing containers..."
	case actionLogs:
		actionLabel = "Fetching container logs..."
	}

	b.WriteString(spinnerStyle.Render(fmt.Sprintf("  %s %s", spinnerFrame, actionLabel)))
	b.WriteString("\n")
	if m.projectName != "" {
		b.WriteString(helpStyle(fmt.Sprintf("    project: %s", m.projectName)))
		b.WriteString("\n")
	}
	if m.dryRun {
		b.WriteString("\n")
		b.WriteString(warnStyle("    [DRY-RUN] No changes will be made"))
	}

	b.WriteString("\n\n")
	b.WriteString(separator)
	b.WriteString("\n\n")
	b.WriteString(footerStyle("processing..."))

	return m.border(b.String())
}

func (m model) resultView() string {
	var b strings.Builder

	b.WriteString(m.header())
	b.WriteString("\n\n")
	b.WriteString(separator)
	b.WriteString("\n\n")

	if m.err != nil {
		b.WriteString(errorStyle("  ✗ Error"))
		b.WriteString("\n\n")
		b.WriteString(outputStyle(m.err.Error()))
	} else if m.action == actionList || m.action == actionLogs {
		label := "Running Containers"
		if m.action == actionLogs {
			label = "Container Logs"
		}
		b.WriteString(infoStyle(fmt.Sprintf("  %s", label)))
		b.WriteString("\n\n")
		lines := strings.Split(strings.TrimSpace(m.output), "\n")
		for _, line := range lines {
			b.WriteString(outputStyle(line))
			b.WriteString("\n")
		}
	} else {
		b.WriteString(successStyle("  ✓ Success"))
		b.WriteString("\n\n")
		b.WriteString(outputStyle(m.output))
	}

	b.WriteString("\n\n")
	b.WriteString(separator)
	b.WriteString("\n\n")
	b.WriteString(footerStyle("enter back to menu • q quit"))

	return m.border(b.String())
}

func (m model) errorView() string {
	var b strings.Builder

	b.WriteString(m.header())
	b.WriteString("\n\n")
	b.WriteString(separator)
	b.WriteString("\n\n")

	b.WriteString(errorStyle("  ✗ Error"))
	b.WriteString("\n\n")
	b.WriteString(outputStyle(m.err.Error()))
	b.WriteString("\n\n")

	b.WriteString(separator)
	b.WriteString("\n\n")
	b.WriteString(footerStyle("enter back to menu • q quit"))

	return m.border(b.String())
}
