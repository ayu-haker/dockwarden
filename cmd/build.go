package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/opencode/dockwarden/docker"
)

var buildCmd = &cobra.Command{
	Use:   "build [folder]",
	Short: "Build Docker image for a project",
	Long: `Build a Docker image from a given folder, tag it with the project name,
and optionally run docker compose.

Example:
  dockwarden build ./myapp -p myproject
  dockwarden build ./myapp -p myproject --compose
  dockwarden build ./myapp -p myproject --tag v1.0.0`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		projectName, _ := cmd.Flags().GetString("project")
		if projectName == "" {
			if viperCfg != nil && viperCfg.ProjectName != "" {
				projectName = viperCfg.ProjectName
			} else {
				return fmt.Errorf("project name is required (use --project or set in config)")
			}
		}

		imageTag, _ := cmd.Flags().GetString("tag")
		if imageTag == "" && viperCfg != nil {
			imageTag = viperCfg.ImageTag
		}
		if imageTag == "" {
			imageTag = "latest"
		}

		dockerfile, _ := cmd.Flags().GetString("dockerfile")
		if dockerfile == "" && viperCfg != nil {
			dockerfile = viperCfg.Dockerfile
		}
		if dockerfile == "" {
			dockerfile = "Dockerfile"
		}

		composeFile, _ := cmd.Flags().GetString("compose-file")
		if composeFile == "" && viperCfg != nil {
			composeFile = viperCfg.ComposeFile
		}
		if composeFile == "" {
			composeFile = "docker-compose.yml"
		}

		runCompose, _ := cmd.Flags().GetBool("compose")
		dryRun, _ := cmd.Flags().GetBool("dry-run")

		cfg := docker.BuildConfig{
			ProjectName: projectName,
			ImageTag:    imageTag,
			Dockerfile:  dockerfile,
			Folder:      args[0],
			ComposeFile: composeFile,
			RunCompose:  runCompose,
			DryRun:      dryRun,
		}

		return docker.BuildImage(cfg)
	},
}

func init() {
	rootCmd.AddCommand(buildCmd)

	buildCmd.Flags().StringP("tag", "t", "latest", "Image tag")
	buildCmd.Flags().StringP("dockerfile", "f", "Dockerfile", "Path to Dockerfile")
	buildCmd.Flags().String("compose-file", "docker-compose.yml", "Path to compose file")
	buildCmd.Flags().Bool("compose", false, "Run docker compose up after build")
}
