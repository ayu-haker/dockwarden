package docker

import (
	"fmt"

	"github.com/opencode/dockwarden/utils"
)

type CleanConfig struct {
	ProjectName string
	DryRun      bool
	Force       bool
}

func CleanProject(cfg CleanConfig) error {
	projectName := cfg.ProjectName
	if projectName == "" {
		return fmt.Errorf("project name is required")
	}

	utils.Log.Infof("Cleaning all resources for project: %s", projectName)

	if err := stopContainers(projectName, cfg.DryRun); err != nil {
		return err
	}

	if err := removeContainers(projectName, cfg.DryRun); err != nil {
		return err
	}

	if err := removeImages(projectName, cfg.DryRun); err != nil {
		return err
	}

	if err := removeVolumes(projectName, cfg.DryRun); err != nil {
		return err
	}

	utils.Log.Infof("Cleanup complete for project: %s", projectName)
	return nil
}

func stopContainers(projectName string, dryRun bool) error {
	label := fmt.Sprintf("project=%s", projectName)

	utils.Log.Infof("Stopping containers with label %s", label)

	args := []string{"stop"}
	containerIDs, err := getResourceIDs("container", label)
	if err != nil {
		return err
	}

	if len(containerIDs) == 0 {
		utils.Log.Infof("No running containers found for project %s", projectName)
		return nil
	}

	args = append(args, containerIDs...)

	if dryRun {
		RunDryRun("docker", args...)
		utils.Log.Warnf("[DRY-RUN] would stop %d container(s)", len(containerIDs))
		return nil
	}

	res := RunCommand("docker", args...)
	if res.Err != nil {
		return fmt.Errorf("failed to stop containers: %w", res.Err)
	}

	utils.Log.Infof("Stopped %d container(s)", len(containerIDs))
	return nil
}

func removeContainers(projectName string, dryRun bool) error {
	label := fmt.Sprintf("project=%s", projectName)

	utils.Log.Infof("Removing containers with label %s", label)

	containerIDs, err := getResourceIDs("container", label)
	if err != nil {
		return err
	}

	if len(containerIDs) == 0 {
		utils.Log.Infof("No containers to remove for project %s", projectName)
		return nil
	}

	args := append([]string{"rm", "-f"}, containerIDs...)

	if dryRun {
		RunDryRun("docker", args...)
		utils.Log.Warnf("[DRY-RUN] would remove %d container(s)", len(containerIDs))
		return nil
	}

	res := RunCommand("docker", args...)
	if res.Err != nil {
		return fmt.Errorf("failed to remove containers: %w", res.Err)
	}

	utils.Log.Infof("Removed %d container(s)", len(containerIDs))
	return nil
}

func removeImages(projectName string, dryRun bool) error {
	label := fmt.Sprintf("project=%s", projectName)

	utils.Log.Infof("Removing images with label %s", label)

	imageIDs, err := getResourceIDs("image", label)
	if err != nil {
		return err
	}

	if len(imageIDs) == 0 {
		utils.Log.Infof("No images to remove for project %s", projectName)
		return nil
	}

	args := append([]string{"rmi", "-f"}, imageIDs...)

	if dryRun {
		RunDryRun("docker", args...)
		utils.Log.Warnf("[DRY-RUN] would remove %d image(s)", len(imageIDs))
		return nil
	}

	res := RunCommand("docker", args...)
	if res.Err != nil {
		return fmt.Errorf("failed to remove images: %w", res.Err)
	}

	utils.Log.Infof("Removed %d image(s)", len(imageIDs))
	return nil
}

func removeVolumes(projectName string, dryRun bool) error {
	label := fmt.Sprintf("project=%s", projectName)

	utils.Log.Infof("Removing volumes with label %s", label)

	volumeNames, err := getResourceIDs("volume", label)
	if err != nil {
		return err
	}

	if len(volumeNames) == 0 {
		utils.Log.Infof("No volumes to remove for project %s", projectName)
		return nil
	}

	args := append([]string{"volume", "rm", "-f"}, volumeNames...)

	if dryRun {
		RunDryRun("docker", args...)
		utils.Log.Warnf("[DRY-RUN] would remove %d volume(s)", len(volumeNames))
		return nil
	}

	res := RunCommand("docker", args...)
	if res.Err != nil {
		return fmt.Errorf("failed to remove volumes: %w", res.Err)
	}

	utils.Log.Infof("Removed %d volume(s)", len(volumeNames))
	return nil
}

func getResourceIDs(resource, label string) ([]string, error) {
	filterFlag := fmt.Sprintf("label=%s", label)

	var args []string
	switch resource {
	case "container":
		args = []string{"container", "ls", "--filter", filterFlag, "--format", "{{.ID}}"}
	case "image":
		args = []string{"image", "ls", "--filter", filterFlag, "--format", "{{.ID}}"}
	case "volume":
		args = []string{"volume", "ls", "--filter", filterFlag, "--format", "{{.Name}}"}
	default:
		return nil, fmt.Errorf("unknown resource type: %s", resource)
	}

	res := RunCommand("docker", args...)
	if res.Err != nil {
		return nil, fmt.Errorf("failed to list %s: %w", resource, res.Err)
	}

	if res.Output == "" {
		return nil, nil
	}

	return splitLines(res.Output), nil
}

func splitLines(output string) []string {
	var lines []string
	for _, line := range splitByNewline(output) {
		trimmed := trimSpace(line)
		if trimmed != "" {
			lines = append(lines, trimmed)
		}
	}
	return lines
}

func splitByNewline(s string) []string {
	if s == "" {
		return nil
	}
	var result []string
	current := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			result = append(result, string(current))
			current = current[:0]
		} else {
			current = append(current, s[i])
		}
	}
	if len(current) > 0 {
		result = append(result, string(current))
	}
	return result
}

func trimSpace(s string) string {
	start, end := 0, len(s)
	for start < end && (s[start] == ' ' || s[start] == '\t' || s[start] == '\r') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t' || s[end-1] == '\r') {
		end--
	}
	return s[start:end]
}


