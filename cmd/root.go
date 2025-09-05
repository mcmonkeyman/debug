package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"

	"github.com/debug/internal"
	"github.com/spf13/cobra"
)

var version = "dev"

var rootCmd = &cobra.Command{
	Use:   "debug [open-type] [item-id]",
	Short: "Speed opening tool for various resource types",
	Long: `debug is a CLI tool for quickly opening different types of resources by ID.
It supports multiple open-types (subscription, project, user, etc.) with qa/dev environments.

Examples:
  debug subscription sub-123     Open subscription in default environment
  debug --env qa project proj-456     Open project in qa environment
  debug list                     List available open-types and items
  debug list subscription        List items for subscription type`,
	Version: version,
	Args:    cobra.RangeArgs(0, 2),
	RunE:    runRootOpen,
	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		configPath, _ := cmd.Flags().GetString("config")
		config, err := internal.LoadConfig(configPath)
		if err != nil {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}

		if len(args) == 0 {
			// Complete open-types
			return config.GetOpenTypes(), cobra.ShellCompDirectiveNoFileComp
		}

		if len(args) == 1 {
			// Complete item IDs for the given open-type
			openType := args[0]
			items := config.GetItemsForType(openType)
			var completions []string
			for _, item := range items {
				completions = append(completions, item.ID)
			}
			return completions, cobra.ShellCompDirectiveNoFileComp
		}

		return nil, cobra.ShellCompDirectiveNoFileComp
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringP("config", "c", "", "config file (default is ~/.config/debug/config.yaml)")
	rootCmd.PersistentFlags().StringP("env", "e", "dev", "environment (dev or qa)")
	rootCmd.PersistentFlags().BoolP("verbose", "v", false, "verbose output")

	rootCmd.RegisterFlagCompletionFunc("env", func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return []string{"dev", "qa"}, cobra.ShellCompDirectiveNoFileComp
	})

	rootCmd.CompletionOptions.DisableDefaultCmd = false
}

func runRootOpen(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return cmd.Help()
	}

	if len(args) != 2 {
		return fmt.Errorf("expected 2 arguments: open-type and item-id")
	}
	
	openType := args[0]
	itemID := args[1]
	env, _ := cmd.Flags().GetString("env")
	configPath, _ := cmd.Flags().GetString("config")
	verbose, _ := cmd.Flags().GetBool("verbose")

	config, err := internal.LoadConfig(configPath)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	url, err := config.GetURL(openType, itemID, env)
	if err != nil {
		return fmt.Errorf("failed to get URL: %w", err)
	}
	
	if verbose {
		fmt.Printf("Opening %s %s in %s: %s\n", openType, itemID, env, url)
	}

	return openURL(url)
}

func openURL(url string) error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		return fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}

	return cmd.Start()
}