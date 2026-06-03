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

func (m model) wrap(content string) string {
	return appStyle("\n" + content + "\n")
}

func (m model) homeView() string {
	var b strings.Builder

	b.WriteString(m.header())
	b.WriteString("\n\n")
	b.WriteString(separator)
	b.WriteString("\n\n")

	for i, choice := range m.choices {
		if i == m.cursor {
			b.WriteString("  " + selectedMenuItemStyle(choice))
		} else {
			b.WriteString("  " + menuItemStyle(choice))
		}
		b.WriteString("\n\n")
	}

	b.WriteString(separator)
	b.WriteString("\n")
	b.WriteString(footerStyle("  ↑/k up  ↓/j down  enter select  q quit"))

	return m.wrap(b.String())
}

func (m model) inputView() string {
	field, ok := m.currentInputField()
	if !ok {
		return m.homeView()
	}

	var b strings.Builder

	b.WriteString(m.header())
	b.WriteString("\n\n")
	b.WriteString(separator)
	b.WriteString("\n\n")

	b.WriteString(promptStyle("? "))
	b.WriteString(helpStyle(field.Prompt))
	b.WriteString("\n\n")

	input := string(m.textBuffer)
	cursor := cursorStyle("█")
	if input == "" {
		b.WriteString(placeholderStyle("  type here...") + " " + cursor)
	} else {
		b.WriteString(inputTextStyle("  " + input + " " + cursor))
	}

	b.WriteString("\n\n")
	b.WriteString(separator)
	b.WriteString("\n")
	b.WriteString(footerStyle("  enter confirm  esc back  q quit"))

	return m.wrap(b.String())
}

func (m model) confirmView() string {
	var b strings.Builder

	b.WriteString(m.header())
	b.WriteString("\n\n")
	b.WriteString(separator)
	b.WriteString("\n\n")

	b.WriteString(warnStyle("  ⚠  DESTRUCTIVE ACTION"))
	b.WriteString("\n\n")
	b.WriteString(outputStyle(fmt.Sprintf(
		"This will remove ALL Docker resources for project '%s':",
		m.inputs["project"],
	)))
	b.WriteString("\n  ")
	b.WriteString(dotStyle("• containers"))
	b.WriteString("\n  ")
	b.WriteString(dotStyle("• images"))
	b.WriteString("\n  ")
	b.WriteString(dotStyle("• volumes"))
	b.WriteString("\n\n")

	dryLabel := "○"
	if m.dryRun {
		dryLabel = "●"
	}
	b.WriteString(outputStyle(fmt.Sprintf("  %s Dry-run (simulate only, no changes)", dryLabel)))
	b.WriteString("\n\n")

	b.WriteString("  " + confirmYesStyle("  Yes, clean everything  "))
	b.WriteString("\n\n")

	b.WriteString(separator)
	b.WriteString("\n")
	b.WriteString(footerStyle("  y confirm  n/esc cancel  d toggle dry-run"))

	return m.wrap(b.String())
}

func (m model) loadingView() string {
	var b strings.Builder

	b.WriteString(m.header())
	b.WriteString("\n\n")
	b.WriteString(separator)
	b.WriteString("\n\n")

	frame := ""
	if m.spinnerIdx < len(spinnerFrames) {
		frame = spinnerFrames[m.spinnerIdx]
	}

	label := ""
	switch m.action {
	case actionBuild:
		label = "Building Docker image..."
	case actionCompose:
		label = "Starting Docker Compose..."
	case actionClean:
		label = "Cleaning project resources..."
	case actionList:
		label = "Listing containers..."
	case actionLogs:
		label = "Fetching container logs..."
	}

	b.WriteString(spinnerStyle(fmt.Sprintf("  %s %s", frame, label)))
	b.WriteString("\n")
	if p := m.inputs["project"]; p != "" {
		b.WriteString(infoStyle(fmt.Sprintf("    project: %s", p)))
		b.WriteString("\n")
	}
	if m.dryRun {
		b.WriteString("\n")
		b.WriteString(warnStyle("    [DRY-RUN] No actual changes will be made"))
	}

	b.WriteString("\n\n")
	b.WriteString(separator)
	b.WriteString("\n")
	b.WriteString(footerStyle("  processing..."))

	return m.wrap(b.String())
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
		heading := "Running Containers"
		if m.action == actionLogs {
			heading = "Container Logs"
		}
		b.WriteString(infoStyle(fmt.Sprintf("  %s", heading)))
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
	b.WriteString("\n")
	b.WriteString(footerStyle("  enter/esc back to menu  q quit"))

	return m.wrap(b.String())
}
