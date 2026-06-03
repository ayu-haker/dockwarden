package docker

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"

	"github.com/opencode/dockwarden/utils"
)

type Result struct {
	Output string
	Err    error
}

func RunCommand(name string, args ...string) Result {
	utils.Log.Debugf("exec: %s %s", name, strings.Join(args, " "))

	cmd := exec.Command(name, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	output := strings.TrimSpace(stdout.String())
	errOutput := strings.TrimSpace(stderr.String())

	if err != nil {
		if errOutput != "" {
			return Result{Err: fmt.Errorf("%s: %s", err.Error(), errOutput)}
		}
		return Result{Err: fmt.Errorf("%s: %w", output, err)}
	}

	if errOutput != "" {
		utils.Log.Warnf("stderr: %s", errOutput)
	}

	return Result{Output: output}
}

func RunDryRun(name string, args ...string) {
	utils.Log.Warnf("[DRY-RUN] would execute: %s %s", name, strings.Join(args, " "))
}

func EnsureDockerAvailable() error {
	res := RunCommand("docker", "version", "--format", "{{.Server.Version}}")
	if res.Err != nil {
		return fmt.Errorf("docker is not available: %w", res.Err)
	}
	utils.Log.Debugf("docker version: %s", res.Output)
	return nil
}
