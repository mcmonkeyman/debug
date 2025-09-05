package cmd

import (
	"fmt"

	"github.com/debug/internal"
	"github.com/spf13/cobra"
)

var openCmd = &cobra.Command{
	Use:   "open [open-type] [item-id]",
	Short: "Open a resource URL",
	Long:  "Open a resource URL in the default browser for the specified open-type and item ID",
	Args:  cobra.ExactArgs(2),
	RunE:  runOpen,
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

func runOpen(cmd *cobra.Command, args []string) error {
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


func init() {
	rootCmd.AddCommand(openCmd)
}