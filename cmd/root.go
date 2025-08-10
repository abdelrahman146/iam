package cmd

import (
	"github.com/abdelrahman146/iam/internal/config"
	"os"

	"github.com/spf13/cobra"
)

var cfgFile string

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "iam",
	Short: "Standalone authentication and authorization service.",
	Long:  `iam: A stateless microservice for modern authentication and authorization, providing JWTs, RBAC, and ABAC via a configurable API.`,
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(config.InitConfig(cfgFile))

	// Here we can define flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for the application.

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.iam.yaml)")
}
