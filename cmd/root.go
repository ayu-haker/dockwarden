package cmd

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/opencode/dockwarden/config"
	"github.com/opencode/dockwarden/docker"
	"github.com/opencode/dockwarden/utils"
)

var (
	cfgFile  string
	verbose  bool
	viperCfg *config.Config
)

var rootCmd = &cobra.Command{
	Use:   "dockwarden",
	Short: "Dockwarden - Docker Project Lifecycle Manager",
	Long: `A DevOps utility tool that manages Docker projects using labels.
Build, clean, and manage Docker resources isolated by project labels.`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		utils.InitLogger(verbose)

		v, err := config.LoadConfig(cfgFile)
		if err != nil {
			return err
		}

		parsedCfg, err := config.ParseConfig(v)
		if err != nil {
			return err
		}
		viperCfg = parsedCfg

		if err := dockerCheck(); err != nil {
			return err
		}

		return nil
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default ./dockwarden.yaml)")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "verbose output")

	rootCmd.PersistentFlags().StringP("project", "p", "", "Docker project name")
	rootCmd.PersistentFlags().Bool("dry-run", false, "simulate without making changes")
	rootCmd.PersistentFlags().Bool("force", false, "skip confirmation prompts")
}

func initConfig() {}

func dockerCheck() error {
	return docker.EnsureDockerAvailable()
}
