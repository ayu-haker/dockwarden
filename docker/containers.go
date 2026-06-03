package docker

import (
	"fmt"
	"strings"
)

type ContainerInfo struct {
	ID     string
	Name   string
	Image  string
	Status string
	Ports  string
}

func ListContainers(projectName string) ([]ContainerInfo, error) {
	label := fmt.Sprintf("project=%s", projectName)

	args := []string{
		"container", "ls",
		"--filter", fmt.Sprintf("label=%s", label),
		"--format", "{{.ID}}|{{.Names}}|{{.Image}}|{{.Status}}|{{.Ports}}",
	}

	res := RunCommand("docker", args...)
	if res.Err != nil {
		return nil, fmt.Errorf("failed to list containers: %w", res.Err)
	}

	if res.Output == "" {
		return nil, nil
	}

	lines := strings.Split(res.Output, "\n")
	containers := make([]ContainerInfo, 0, len(lines))

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		parts := strings.SplitN(line, "|", 5)
		if len(parts) < 4 {
			continue
		}

		c := ContainerInfo{
			ID:    parts[0],
			Name:  parts[1],
			Image: parts[2],
		}

		if len(parts) > 3 {
			c.Status = parts[3]
		}
		if len(parts) > 4 {
			c.Ports = parts[4]
		}

		containers = append(containers, c)
	}

	return containers, nil
}
