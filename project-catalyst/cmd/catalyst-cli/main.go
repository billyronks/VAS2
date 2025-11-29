package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	version = "1.0.0"
	cfgFile string
)

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

var rootCmd = &cobra.Command{
	Use:   "catalyst",
	Short: "Catalyst Platform CLI - AI-powered workflow orchestration",
	Long: `Catalyst CLI is a powerful command-line interface for the Catalyst Platform.

Create, deploy, and manage workflows with AI assistance. Build complex automation,
integrate services, and orchestrate multi-channel messaging - all from your terminal.

Features:
  • AI-powered workflow generation from natural language
  • Visual workflow builder (interactive mode)
  • Template marketplace with 100+ pre-built workflows
  • Real-time execution monitoring and debugging
  • Multi-environment deployment (dev/staging/prod)
  • Performance profiling and optimization
  • Team collaboration with version control`,
	Version: version,
}

func init() {
	cobra.OnInitialize(initConfig)

	// Global flags
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default: $HOME/.catalyst/config.yaml)")
	rootCmd.PersistentFlags().String("api-url", "http://localhost:8080", "Catalyst API URL")
	rootCmd.PersistentFlags().String("api-key", "", "API key for authentication")
	rootCmd.PersistentFlags().String("tenant-id", "", "Tenant ID")
	rootCmd.PersistentFlags().String("region", "us-east", "Preferred region")
	rootCmd.PersistentFlags().Bool("verbose", false, "Verbose output")
	rootCmd.PersistentFlags().String("format", "table", "Output format (table|json|yaml)")

	// Bind flags to viper
	viper.BindPFlag("api_url", rootCmd.PersistentFlags().Lookup("api-url"))
	viper.BindPFlag("api_key", rootCmd.PersistentFlags().Lookup("api-key"))
	viper.BindPFlag("tenant_id", rootCmd.PersistentFlags().Lookup("tenant-id"))
	viper.BindPFlag("region", rootCmd.PersistentFlags().Lookup("region"))
	viper.BindPFlag("verbose", rootCmd.PersistentFlags().Lookup("verbose"))
	viper.BindPFlag("format", rootCmd.PersistentFlags().Lookup("format"))

	// Add commands
	rootCmd.AddCommand(workflowCmd)
	rootCmd.AddCommand(createCmd)
	rootCmd.AddCommand(deployCmd)
	rootCmd.AddCommand(executeCmd)
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(describeCmd)
	rootCmd.AddCommand(deleteCmd)
	rootCmd.AddCommand(logsCmd)
	rootCmd.AddCommand(metricsCmd)
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(aiCmd)
	rootCmd.AddCommand(templateCmd)
	rootCmd.AddCommand(exportCmd)
	rootCmd.AddCommand(importCmd)
	rootCmd.AddCommand(validateCmd)
	rootCmd.AddCommand(diffCmd)
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error getting home directory: %v\n", err)
			os.Exit(1)
		}

		// Search config in home directory
		viper.AddConfigPath(home + "/.catalyst")
		viper.SetConfigType("yaml")
		viper.SetConfigName("config")
	}

	viper.AutomaticEnv()
	viper.SetEnvPrefix("CATALYST")

	if err := viper.ReadInConfig(); err == nil {
		if viper.GetBool("verbose") {
			fmt.Fprintf(os.Stderr, "Using config file: %s\n", viper.ConfigFileUsed())
		}
	}
}
