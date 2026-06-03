package tui

import (
	tea "github.com/charmbracelet/bubbletea"
)

func (m *model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.state {
	case stateHome:
		return m.handleHomeKey(msg)
	case stateInput:
		return m.handleInputKey(msg)
	case stateConfirm:
		return m.handleConfirmKey(msg)
	case stateLoading:
		return m, nil
	case stateResult:
		return m.handleResultKey(msg)
	}
	return m, nil
}

func (m *model) handleHomeKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(m.choices)-1 {
			m.cursor++
		}
	case "enter":
		switch m.cursor {
		case 0:
			m.startInput(actionBuild)
		case 1:
			m.startInput(actionCompose)
		case 2:
			m.startInput(actionClean)
		case 3:
			m.startInput(actionList)
		case 4:
			m.startInput(actionLogs)
		case 5:
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m *model) handleInputKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "q":
		if m.textBuffer == nil || len(m.textBuffer) == 0 {
			return m, tea.Quit
		}
		return m, nil
	case "esc":
		m.resetToHome()
		return m, nil
	case "enter":
		value := string(m.textBuffer)
		field, ok := m.currentInputField()
		if !ok {
			m.resetToHome()
			return m, nil
		}
		if value == "" && !field.Optional {
			return m, nil
		}
		m.storeInput(value)

		if m.action == actionClean && m.inputStep == 0 {
			m.textBuffer = []rune{}
			m.state = stateConfirm
			return m, nil
		}
		return m.advanceInput()
	case "backspace":
		if len(m.textBuffer) > 0 {
			m.textBuffer = m.textBuffer[:len(m.textBuffer)-1]
		}
	default:
		if msg.Type == tea.KeyRunes {
			m.textBuffer = append(m.textBuffer, msg.Runes...)
		}
	}
	return m, nil
}

func (m *model) handleConfirmKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y":
		return m.executeAction()
	case "n", "esc":
		m.resetToHome()
		return m, nil
	case "d":
		m.dryRun = !m.dryRun
	case "ctrl+c":
		return m, tea.Quit
	}
	return m, nil
}

func (m *model) handleResultKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		m.resetToHome()
		return m, nil
	case "q", "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.resetToHome()
		return m, nil
	}
	return m, nil
}
