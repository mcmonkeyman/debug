package main

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

func setDefaultEnv(newEnv string) error {
	configPath := os.ExpandEnv("${HOME}/.config/debug/config.yaml")
	content, err := os.ReadFile(configPath)
	if err != nil {
		return err
	}
	
	// Replace the default_env line
	envRegex := regexp.MustCompile(`default_env:\s*\w+`)
	newContent := envRegex.ReplaceAllString(string(content), fmt.Sprintf("default_env: %s", newEnv))
	
	return os.WriteFile(configPath, []byte(newContent), 0644)
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("No arguments provided")
		os.Exit(1)
	}

	arg := strings.TrimSpace(os.Args[1])
	if arg == "" {
		fmt.Println("No arguments provided")
		os.Exit(1)
	}

	// Handle environment setting commands
	if strings.HasPrefix(arg, "env-set-") {
		env := strings.TrimPrefix(arg, "env-set-")
		if env == "qa" || env == "prod" {
			err := setDefaultEnv(env)
			if err != nil {
				fmt.Printf("Error setting environment: %s", err)
				os.Exit(1)
			}
			fmt.Printf("✅ Default environment changed to %s", strings.ToUpper(env))
			return
		}
		fmt.Printf("Invalid environment: %s (only qa, prod supported)", env)
		os.Exit(1)
	}

	parts := strings.Fields(arg)

	if len(parts) == 1 {
		openType := parts[0]
		cmd := exec.Command("/usr/local/bin/debug", "list", openType)
		output, err := cmd.CombinedOutput()
		
		if err != nil {
			fmt.Printf("Error listing %s: %s", openType, string(output))
		} else {
			fmt.Printf("Items for %s:\n%s", openType, string(output))
		}
		return
	}

	if len(parts) != 2 {
		fmt.Printf("Invalid format: expected 'open-type item-id', got '%s'", arg)
		os.Exit(1)
	}

	openType := parts[0]
	itemID := parts[1]

	cmd := exec.Command("/usr/local/bin/debug", openType, itemID)
	output, err := cmd.CombinedOutput()
	
	if err != nil {
		fmt.Printf("Error opening %s %s: %s", openType, itemID, string(output))
		os.Exit(1)
	}

	fmt.Printf("Opened %s %s", openType, itemID)
}