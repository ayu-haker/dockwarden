package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/opencode/dockwarden/docker"
	"github.com/opencode/dockwarden/utils"
)

var cleanCmd = &cobra.Command{
	Use:   "clean",
	Short: "Clean all Docker resources for a project",
	Long: `Stop and remove all containers, images, and volumes
labeled with the specified project name.

Example:
  dockwarden clean -p myproject
  dockwarden clean -p myproject --dry-run
  dockwarden clean -p myproject --force`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		projectName, _ := cmd.Flags().GetString("project")
		if projectName == "" {
			if viperCfg != nil && viperCfg.ProjectName != "" {
				projectName = viperCfg.ProjectName
			} else {
				return fmt.Errorf("project name is required (use --project or set in config)")
			}
		}

		dryRun, _ := cmd.Flags().GetBool("dry-run")
		force, _ := cmd.Flags().GetBool("force")

		if !dryRun && !force {
			if !utils.ConfirmAction(
				"This will remove ALL containers, images, and volumes for project '%s'. Continue?",
				projectName,
			) {
				utils.Log.Info("Cleanup cancelled by user")
				return nil
			}
		}

		cfg := docker.CleanConfig{
			ProjectName: projectName,
			DryRun:      dryRun,
			Force:       force,
		}

		return docker.CleanProject(cfg)
	},
}

func init() {
	rootCmd.AddCommand(cleanCmd)
}
