package cmd

import (
	"fmt"
	"strings"

	"github.com/debug/internal"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list [open-type]",
	Short: "List available open-types and items",
	Long:  "List all available open-types and their items with IDs and descriptions",
	Args:  cobra.MaximumNArgs(1),
	RunE:  runList,
	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) != 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}

		configPath, _ := cmd.Flags().GetString("config")
		config, err := internal.LoadConfig(configPath)
		if err != nil {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}

		return config.GetOpenTypes(), cobra.ShellCompDirectiveNoFileComp
	},
}

func runList(cmd *cobra.Command, args []string) error {
	configPath, _ := cmd.Flags().GetString("config")
	env, _ := cmd.Flags().GetString("env")

	config, err := internal.LoadConfig(configPath)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	if len(config.OpenTypes) == 0 {
		fmt.Println("No open-types configured")
		return nil
	}

	// If specific open-type requested, show only that
	if len(args) == 1 {
		openType := args[0]
		ot, exists := config.OpenTypes[openType]
		if !exists {
			return fmt.Errorf("open-type '%s' not found", openType)
		}

		fmt.Printf("Open-type: %s (%s)\n", ot.Name, openType)
		fmt.Printf("Description: %s\n", ot.Description)
		fmt.Printf("Environment: %s\n\n", env)

		items := config.GetItemsForType(openType)
		if len(items) == 0 {
			fmt.Printf("No items configured for %s\n", openType)
			return nil
		}

		for _, item := range items {
			url, _ := config.GetURL(openType, item.ID, env)
			fmt.Printf("ID: %s\n", item.ID)
			if item.Name != "" {
				fmt.Printf("Name: %s\n", item.Name)
			}
			if item.Description != "" {
				fmt.Printf("Description: %s\n", item.Description)
			}
			fmt.Printf("URL: %s\n", url)
			fmt.Println(strings.Repeat("-", 50))
		}
		return nil
	}

	// Show all open-types
	fmt.Printf("Available open-types (environment: %s):\n\n", env)
	
	for typeKey, ot := range config.OpenTypes {
		fmt.Printf("Type: %s (%s)\n", ot.Name, typeKey)
		fmt.Printf("Description: %s\n", ot.Description)
		
		items := config.GetItemsForType(typeKey)
		fmt.Printf("Items: %d configured\n", len(items))
		
		if len(items) > 0 {
			fmt.Printf("Sample items:\n")
			limit := 3
			if len(items) < limit {
				limit = len(items)
			}
			for i := 0; i < limit; i++ {
				item := items[i]
				url, _ := config.GetURL(typeKey, item.ID, env)
				fmt.Printf("  - %s", item.ID)
				if item.Name != "" {
					fmt.Printf(" (%s)", item.Name)
				}
				fmt.Printf(" → %s\n", url)
			}
			if len(items) > limit {
				fmt.Printf("  ... and %d more\n", len(items)-limit)
			}
		}
		
		fmt.Println(strings.Repeat("=", 60))
	}

	fmt.Printf("\nUsage: debug <open-type> <item-id>\n")
	fmt.Printf("List specific type: debug list <open-type>\n")

	return nil
}

func init() {
	rootCmd.AddCommand(listCmd)
}