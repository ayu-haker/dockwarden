package docker

import (
	"fmt"
	"path/filepath"

	"github.com/opencode/dockwarden/utils"
)

type BuildConfig struct {
	ProjectName string
	ImageTag    string
	Dockerfile  string
	Folder      string
	ComposeFile string
	RunCompose  bool
	DryRun      bool
}

func BuildImage(cfg BuildConfig) error {
	projectName := cfg.ProjectName
	if projectName == "" {
		return fmt.Errorf("project name is required")
	}

	absFolder, err := filepath.Abs(cfg.Folder)
	if err != nil {
		return fmt.Errorf("invalid folder path: %w", err)
	}

	tag := fmt.Sprintf("%s:%s", projectName, cfg.ImageTag)
	utils.Log.Infof("Building image %s from %s", tag, absFolder)

	args := []string{
		"build",
		"-f", cfg.Dockerfile,
		"-t", tag,
		"--label", fmt.Sprintf("project=%s", projectName),
		absFolder,
	}

	if cfg.DryRun {
		RunDryRun("docker", args...)
		return nil
	}

	res := RunCommand("docker", args...)
	if res.Err != nil {
		return fmt.Errorf("build failed: %w", res.Err)
	}

	utils.Log.Infof("Successfully built image: %s", tag)

	if cfg.RunCompose {
		return runCompose(projectName, cfg.ComposeFile, cfg.DryRun)
	}

	return nil
}

func RunComposeUp(cfg BuildConfig) error {
	projectName := cfg.ProjectName
	if projectName == "" {
		return fmt.Errorf("project name is required")
	}
	return runCompose(projectName, cfg.ComposeFile, cfg.DryRun)
}

func runCompose(projectName, composeFile string, dryRun bool) error {
	utils.Log.Infof("Starting docker compose for project: %s", projectName)

	args := []string{
		"compose",
		"-p", projectName,
		"-f", composeFile,
		"up", "-d",
	}

	if dryRun {
		RunDryRun("docker", args...)
		return nil
	}

	res := RunCommand("docker", args...)
	if res.Err != nil {
		return fmt.Errorf("compose up failed: %w", res.Err)
	}

	utils.Log.Infof("Services for project %s started", projectName)
	return nil
}
