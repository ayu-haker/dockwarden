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
	stateMenu state = iota
	stateInputProject
	stateInputFolder
	stateInputTag
	stateInputComposeFile
	stateConfirmClean
	stateRunning
	stateResult
	stateListContainers
	stateLogsResult
	stateError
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

type tickMsg struct{}

type model struct {
	state       state
	cursor      int
	choices     []string
	projectName string
	folder      string
	tag         string
	composeFile string
	dryRun      bool
	output      string
	err         error
	loading     bool
	action      action
	textInput   []rune
	spinnerIdx  int
}

func InitialModel() model {
	return model{
		state:       stateMenu,
		cursor:      0,
		choices:     []string{"Build Docker Project", "Run Docker Compose", "Clean Project", "List Running Containers", "View Container Logs", "Exit"},
		projectName: "",
		folder:      "",
		tag:         "latest",
		composeFile: "docker-compose.yml",
		dryRun:      false,
		output:      "",
		err:         nil,
		loading:     false,
		action:      actionNone,
		textInput:   []rune{},
		spinnerIdx:  0,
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
		if m.loading {
			return m, tickCmd()
		}
		return m, nil
	case dockerResultMsg:
		return m.handleDockerResult(msg)
	case errorMsg:
		return m.handleError(msg)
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

type errorMsg struct {
	err error
}

func dockerExecCmd(action action, projectName, folder, tag, composeFile string, dryRun bool) tea.Cmd {
	return func() tea.Msg {
		switch action {
		case actionBuild:
			cfg := docker.BuildConfig{
				ProjectName: projectName,
				ImageTag:    tag,
				Dockerfile:  "Dockerfile",
				Folder:      folder,
				ComposeFile: composeFile,
				RunCompose:  false,
				DryRun:      dryRun,
			}
			err := docker.BuildImage(cfg)
			if err != nil {
				return errorMsg{err}
			}
			return dockerResultMsg{output: fmt.Sprintf("Image %s:%s built successfully.", projectName, tag)}

		case actionCompose:
			cfg := docker.BuildConfig{
				ProjectName: projectName,
				ComposeFile: composeFile,
				DryRun:      dryRun,
			}
			err := docker.RunComposeUp(cfg)
			if err != nil {
				return errorMsg{err}
			}
			return dockerResultMsg{output: fmt.Sprintf("Docker Compose for %s started.", projectName)}

		case actionClean:
			cfg := docker.CleanConfig{
				ProjectName: projectName,
				DryRun:      dryRun,
				Force:       true,
			}
			err := docker.CleanProject(cfg)
			if err != nil {
				return errorMsg{err}
			}
			suffix := ""
			if dryRun {
				suffix = " (dry-run)"
			}
			return dockerResultMsg{output: fmt.Sprintf("Project %s cleaned.%s", projectName, suffix)}

		case actionList:
			containers, err := docker.ListContainers(projectName)
			if err != nil {
				return errorMsg{err}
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
			logs, err := docker.GetProjectLogs(projectName)
			if err != nil {
				return errorMsg{err}
			}
			return dockerResultMsg{output: logs}
		}
		return nil
	}
}

func (m model) View() string {
	switch m.state {
	case stateMenu:
		return m.menuView()
	case stateInputProject:
		return m.inputView("Enter project name:")
	case stateInputFolder:
		return m.inputView("Enter folder path:")
	case stateInputTag:
		return m.inputView("Enter image tag (default: latest):")
	case stateInputComposeFile:
		return m.inputView("Enter compose file path (default: docker-compose.yml):")
	case stateConfirmClean:
		return m.confirmView()
	case stateRunning:
		return m.runningView()
	case stateResult:
		return m.resultView()
	case stateListContainers:
		return m.resultView()
	case stateLogsResult:
		return m.resultView()
	case stateError:
		return m.errorView()
	}
	return ""
}
