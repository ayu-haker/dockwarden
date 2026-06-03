package tui

import (
	tea "github.com/charmbracelet/bubbletea"
)

func (m *model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.state {
	case stateMenu:
		return m.handleMenuKey(msg)
	case stateInputProject, stateInputFolder, stateInputTag, stateInputComposeFile:
		return m.handleInputKey(msg)
	case stateConfirmClean:
		return m.handleConfirmKey(msg)
	case stateRunning:
		return m, nil
	case stateResult, stateListContainers, stateLogsResult, stateError:
		return m.handleResultKey(msg)
	}
	return m, nil
}

func (m *model) handleMenuKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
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
			m.state = stateInputProject
			m.action = actionBuild
			m.textInput = []rune{}
		case 1:
			m.state = stateInputProject
			m.action = actionCompose
			m.textInput = []rune{}
		case 2:
			m.state = stateInputProject
			m.action = actionClean
			m.textInput = []rune{}
		case 3:
			m.state = stateInputProject
			m.action = actionList
			m.textInput = []rune{}
		case 4:
			m.state = stateInputProject
			m.action = actionLogs
			m.textInput = []rune{}
		case 5:
			return m, tea.Quit
		}
	}

	return m, nil
}

func (m *model) handleInputKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		return m, tea.Quit

	case "esc":
		m.state = stateMenu
		m.textInput = []rune{}
		m.action = actionNone

	case "enter":
		value := string(m.textInput)

		switch m.state {
		case stateInputProject:
			if value == "" {
				return m, nil
			}
			m.projectName = value
			m.textInput = []rune{}

			switch m.action {
			case actionBuild:
				m.state = stateInputFolder
			case actionCompose:
				m.state = stateInputComposeFile
			case actionClean:
				m.state = stateConfirmClean
			case actionList:
				m.state = stateRunning
				m.loading = true
				return m, tea.Batch(dockerExecCmd(actionList, m.projectName, "", "", "", false), tickCmd())
			case actionLogs:
				m.state = stateRunning
				m.loading = true
				return m, tea.Batch(dockerExecCmd(actionLogs, m.projectName, "", "", "", false), tickCmd())
			}

		case stateInputFolder:
			if value == "" {
				return m, nil
			}
			m.folder = value
			m.textInput = []rune{}
			m.state = stateInputTag

		case stateInputTag:
			if value == "" {
				value = "latest"
			}
			m.tag = value
			m.textInput = []rune{}
			m.dryRun = false
			m.state = stateRunning
			m.loading = true
			return m, tea.Batch(dockerExecCmd(actionBuild, m.projectName, m.folder, m.tag, m.composeFile, false), tickCmd())

		case stateInputComposeFile:
			if value == "" {
				value = "docker-compose.yml"
			}
			m.composeFile = value
			m.textInput = []rune{}
			m.dryRun = false
			m.state = stateRunning
			m.loading = true
			return m, tea.Batch(dockerExecCmd(actionCompose, m.projectName, "", "", m.composeFile, false), tickCmd())
		}

	case "backspace":
		if len(m.textInput) > 0 {
			m.textInput = m.textInput[:len(m.textInput)-1]
		}

	default:
		if msg.Type == tea.KeyRunes {
			m.textInput = append(m.textInput, msg.Runes...)
		}
	}

	return m, nil
}

func (m *model) handleConfirmKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y":
		m.state = stateRunning
		m.loading = true
		return m, tea.Batch(dockerExecCmd(actionClean, m.projectName, "", "", "", m.dryRun), tickCmd())

	case "n", "esc":
		m.state = stateMenu
		m.textInput = []rune{}

	case "d":
		m.dryRun = !m.dryRun

	case "ctrl+c", "q":
		return m, tea.Quit
	}

	return m, nil
}

func (m *model) handleResultKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		m.state = stateMenu
		m.textInput = []rune{}
		m.output = ""
		m.err = nil
		m.action = actionNone
		m.loading = false

	case "q", "ctrl+c":
		return m, tea.Quit
	}

	return m, nil
}

func (m *model) handleDockerResult(msg dockerResultMsg) (tea.Model, tea.Cmd) {
	m.loading = false
	m.output = msg.output
	switch m.action {
	case actionList:
		m.state = stateListContainers
	case actionLogs:
		m.state = stateLogsResult
	default:
		m.state = stateResult
	}
	return m, nil
}

func (m *model) handleError(msg errorMsg) (tea.Model, tea.Cmd) {
	m.loading = false
	m.err = msg.err
	m.state = stateError
	return m, nil
}

var _ tea.Model = (*model)(nil)
