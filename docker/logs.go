package docker

import (
	"fmt"
	"strings"
)

func GetProjectLogs(projectName string) (string, error) {
	label := fmt.Sprintf("project=%s", projectName)

	containerIDs, err := getResourceIDs("container", label)
	if err != nil {
		return "", fmt.Errorf("failed to list containers: %w", err)
	}

	if len(containerIDs) == 0 {
		return "No containers found for this project.", nil
	}

	var b strings.Builder

	for _, cid := range containerIDs {
		// Get container name for the header
		infoArgs := []string{
			"container", "inspect",
			"--format", "{{.Name}}",
			cid,
		}
		res := RunCommand("docker", infoArgs...)
		name := strings.TrimPrefix(strings.TrimSpace(res.Output), "/")
		if name == "" {
			name = cid
		}

		fmt.Fprintf(&b, "━━━ Container: %s ━━━\n", name)

		logArgs := []string{
			"logs",
			"--tail", "50",
			"--timestamps",
			cid,
		}

		logRes := RunCommand("docker", logArgs...)
		if logRes.Err != nil {
			fmt.Fprintf(&b, "  (no logs available)\n")
		} else {
			logLines := strings.Split(strings.TrimSpace(logRes.Output), "\n")
			for _, line := range logLines {
				fmt.Fprintf(&b, "  %s\n", line)
			}
		}
		b.WriteString("\n")
	}

	return strings.TrimRight(b.String(), "\n"), nil
}
