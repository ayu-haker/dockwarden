package tui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/opencode/dockwarden/docker"
)

var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

type state int

const (
	stateHome state = iota
	stateInput
	stateConfirm
	stateLoading
	stateResult
)

type action int

const (
	actionNone action = iota
	actionBuild
	actionCompose
	actionClean
	actionList
	actionLogs
)

type inputField struct {
	Prompt   string
	StoreKey string
	Optional bool
}

var inputSequences = map[action][]inputField{
	actionBuild: {
		{Prompt: "Enter project name:", StoreKey: "project", Optional: false},
		{Prompt: "Enter folder path:", StoreKey: "folder", Optional: false},
		{Prompt: "Enter image tag (default: latest):", StoreKey: "tag", Optional: true},
	},
	actionCompose: {
		{Prompt: "Enter project name:", StoreKey: "project", Optional: false},
		{Prompt: "Enter compose file (default: docker-compose.yml):", StoreKey: "composeFile", Optional: true},
	},
	actionClean: {
		{Prompt: "Enter project name:", StoreKey: "project", Optional: false},
	},
	actionList: {
		{Prompt: "Enter project name:", StoreKey: "project", Optional: false},
	},
	actionLogs: {
		{Prompt: "Enter project name:", StoreKey: "project", Optional: false},
	},
}

type tickMsg struct{}

type model struct {
	state      state
	cursor     int
	choices    []string
	action     action
	inputStep  int
	inputs     map[string]string
	textBuffer []rune
	dryRun     bool
	output     string
	err        error
	spinnerIdx int
}

func InitialModel() model {
	return model{
		state:   stateHome,
		cursor:  0,
		choices: []string{"Build Docker Project", "Run Docker Compose", "Clean Project", "List Running Containers", "View Container Logs", "Exit"},
		inputs:  make(map[string]string),
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKey(msg)
	case tickMsg:
		m.spinnerIdx = (m.spinnerIdx + 1) % len(spinnerFrames)
		if m.state == stateLoading {
			return m, tickCmd()
		}
		return m, nil
	case dockerResultMsg:
		m.state = stateResult
		m.output = msg.output
		return m, nil
	case dockerErrorMsg:
		m.state = stateResult
		m.err = msg.err
		return m, nil
	}
	return m, nil
}

func tickCmd() tea.Cmd {
	return tea.Tick(80*time.Millisecond, func(t time.Time) tea.Msg {
		return tickMsg{}
	})
}

type dockerResultMsg struct {
	output string
}

type dockerErrorMsg struct {
	err error
}

func (m model) currentInputField() (inputField, bool) {
	fields, ok := inputSequences[m.action]
	if !ok {
		return inputField{}, false
	}
	if m.inputStep < 0 || m.inputStep >= len(fields) {
		return inputField{}, false
	}
	return fields[m.inputStep], true
}

func (m *model) storeInput(value string) {
	field, ok := m.currentInputField()
	if !ok {
		return
	}
	if value == "" && field.Optional {
		switch field.StoreKey {
		case "tag":
			value = "latest"
		case "composeFile":
			value = "docker-compose.yml"
		}
	}
	m.inputs[field.StoreKey] = value
}

func (m *model) advanceInput() tea.Cmd {
	m.inputStep++
	fields := inputSequences[m.action]
	if m.inputStep >= len(fields) {
		return m.executeAction()
	}
	m.textBuffer = []rune{}
	m.state = stateInput
	return nil
}

func (m *model) executeAction() tea.Cmd {
	m.state = stateLoading
	m.spinnerIdx = 0
	m.err = nil
	m.output = ""

	return tea.Batch(
		func() tea.Msg {
			switch m.action {
			case actionBuild:
				cfg := docker.BuildConfig{
					ProjectName: m.inputs["project"],
					ImageTag:    m.inputs["tag"],
					Dockerfile:  "Dockerfile",
					Folder:      m.inputs["folder"],
					DryRun:      false,
				}
				if err := docker.BuildImage(cfg); err != nil {
					return dockerErrorMsg{err}
				}
				return dockerResultMsg{output: fmt.Sprintf("Image %s:%s built successfully.", m.inputs["project"], m.inputs["tag"])}

			case actionCompose:
				cfg := docker.BuildConfig{
					ProjectName: m.inputs["project"],
					ComposeFile: m.inputs["composeFile"],
					DryRun:      false,
				}
				if err := docker.RunComposeUp(cfg); err != nil {
					return dockerErrorMsg{err}
				}
				return dockerResultMsg{output: fmt.Sprintf("Docker Compose for %s started.", m.inputs["project"])}

			case actionClean:
				cfg := docker.CleanConfig{
					ProjectName: m.inputs["project"],
					DryRun:      m.dryRun,
					Force:       true,
				}
				if err := docker.CleanProject(cfg); err != nil {
					return dockerErrorMsg{err}
				}
				suffix := ""
				if m.dryRun {
					suffix = " (dry-run)"
				}
				return dockerResultMsg{output: fmt.Sprintf("Project %s cleaned.%s", m.inputs["project"], suffix)}

			case actionList:
				containers, err := docker.ListContainers(m.inputs["project"])
				if err != nil {
					return dockerErrorMsg{err}
				}
				if len(containers) == 0 {
					return dockerResultMsg{output: "No running containers found for this project."}
				}
				var b strings.Builder
				for _, c := range containers {
					fmt.Fprintf(&b, "ID: %s\n", c.ID)
					fmt.Fprintf(&b, "  Name: %s\n", c.Name)
					fmt.Fprintf(&b, "  Image: %s\n", c.Image)
					fmt.Fprintf(&b, "  Status: %s\n", c.Status)
					fmt.Fprintf(&b, "  Ports: %s\n", c.Ports)
					b.WriteString("\n")
				}
				return dockerResultMsg{output: b.String()}

			case actionLogs:
				logs, err := docker.GetProjectLogs(m.inputs["project"])
				if err != nil {
					return dockerErrorMsg{err}
				}
				return dockerResultMsg{output: logs}
			}
			return nil
		},
		tickCmd(),
	)
}

func (m *model) resetToHome() {
	m.state = stateHome
	m.action = actionNone
	m.inputStep = 0
	m.textBuffer = []rune{}
	m.inputs = make(map[string]string)
	m.dryRun = false
	m.output = ""
	m.err = nil
}

func (m *model) startInput(a action) {
	m.resetToHome()
	m.state = stateInput
	m.action = a
	m.inputStep = 0
	m.textBuffer = []rune{}
}

func (m model) View() string {
	switch m.state {
	case stateHome:
		return m.homeView()
	case stateInput:
		return m.inputView()
	case stateConfirm:
		return m.confirmView()
	case stateLoading:
		return m.loadingView()
	case stateResult:
		return m.resultView()
	}
	return ""
}
