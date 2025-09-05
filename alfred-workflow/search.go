package main

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"

	"github.com/deanishe/awgo"
)

var wf *aw.Workflow

func init() {
	wf = aw.New()
}

func getEnvironmentAndIcon() (string, *aw.Icon) {
	// Get environment from debug CLI
	cmd := exec.Command("/usr/local/bin/debug", "list")
	output, err := cmd.Output()
	if err != nil {
		return "unknown", aw.IconInfo
	}
	
	envRegex := regexp.MustCompile(`environment: (\w+)`)
	matches := envRegex.FindStringSubmatch(string(output))
	
	env := "dev" // default
	if len(matches) > 1 {
		env = matches[1]
	}
	
	// Return appropriate icon based on environment
	switch env {
	case "qa":
		return env, aw.IconInfo // Blue info icon for QA
	case "prod":
		return env, aw.IconError // Red error icon for PROD (be careful!)
	default:
		// Default to QA if unknown environment
		return "qa", aw.IconInfo
	}
}

func getCurrentDefaultEnv() string {
	configPath := os.ExpandEnv("${HOME}/.config/debug/config.yaml")
	content, err := os.ReadFile(configPath)
	if err != nil {
		return "qa" // fallback
	}
	
	envRegex := regexp.MustCompile(`default_env:\s*(\w+)`)
	matches := envRegex.FindStringSubmatch(string(content))
	
	if len(matches) > 1 {
		return matches[1]
	}
	return "qa" // fallback
}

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

func handleEnvironmentCommands(query, currentEnv, currentDefault string) {
	query = strings.TrimSpace(query)
	
	if query == "env" {
		// Show environment options - only QA and PROD
		environments := []string{"qa", "prod"}
		
		for _, env := range environments {
			var icon *aw.Icon
			var subtitle string
			
			switch env {
			case "qa":
				icon = aw.IconInfo
			case "prod":
				icon = aw.IconError
			}
			
			if env == currentDefault {
				subtitle = fmt.Sprintf("Current default environment (active: %s)", currentEnv)
			} else {
				subtitle = fmt.Sprintf("Switch default to %s (current: %s → %s)", env, currentDefault, env)
			}
			
			wf.NewItem(fmt.Sprintf("Set Default: %s", strings.ToUpper(env))).
				Subtitle(subtitle).
				Arg(fmt.Sprintf("env-set-%s", env)).
				Autocomplete(fmt.Sprintf("env %s", env)).
				Icon(icon).
				Valid(true)
		}
		
		// Add cancel option
		wf.NewItem("Cancel").
			Subtitle("Return to debug search").
			Arg("").
			Icon(aw.IconNote).
			Valid(false)
			
	} else if strings.HasPrefix(query, "env ") {
		// Handle specific environment selection
		parts := strings.Fields(query)
		if len(parts) == 2 {
			targetEnv := strings.ToLower(parts[1])
			
			if targetEnv == "qa" || targetEnv == "prod" {
				var icon *aw.Icon
				switch targetEnv {
				case "qa":
					icon = aw.IconInfo  
				case "prod":
					icon = aw.IconError
				}
				
				wf.NewItem(fmt.Sprintf("Set Default Environment: %s", strings.ToUpper(targetEnv))).
					Subtitle(fmt.Sprintf("Change from %s → %s (Press Enter to confirm)", currentDefault, targetEnv)).
					Arg(fmt.Sprintf("env-set-%s", targetEnv)).
					Icon(icon).
					Valid(true)
			} else {
				wf.NewItem("Invalid Environment").
					Subtitle("Available: qa, prod").
					Icon(aw.IconError).
					Valid(false)
			}
		}
	}
}

type OpenType struct {
	Key         string
	Name        string
	Description string
}

type DebugItem struct {
	Type        string
	ID          string
	Name        string
	Description string
}

func getOpenTypes() ([]OpenType, error) {
	cmd := exec.Command("/usr/local/bin/debug", "list")
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	var types []OpenType
	lines := strings.Split(string(output), "\n")
	
	var currentType, currentName, currentDesc string
	
	typeRegex := regexp.MustCompile(`Type: (.+) \((.+)\)`)
	
	for _, line := range lines {
		line = strings.TrimSpace(line)
		
		if matches := typeRegex.FindStringSubmatch(line); matches != nil {
			currentName = matches[1]
			currentType = matches[2]
			continue
		}
		
		if strings.HasPrefix(line, "Description: ") && currentType != "" {
			currentDesc = strings.TrimPrefix(line, "Description: ")
			types = append(types, OpenType{
				Key:         currentType,
				Name:        currentName,
				Description: currentDesc,
			})
		}
	}
	
	return types, nil
}

func getItemsForType(openType string) ([]DebugItem, error) {
	cmd := exec.Command("/usr/local/bin/debug", "list", openType)
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	var items []DebugItem
	lines := strings.Split(string(output), "\n")
	
	var currentItem DebugItem
	
	for _, line := range lines {
		line = strings.TrimSpace(line)
		
		if strings.HasPrefix(line, "ID: ") {
			if currentItem.ID != "" {
				items = append(items, currentItem)
			}
			currentItem = DebugItem{
				Type: openType,
				ID:   strings.TrimPrefix(line, "ID: "),
			}
		} else if strings.HasPrefix(line, "Name: ") {
			currentItem.Name = strings.TrimPrefix(line, "Name: ")
		} else if strings.HasPrefix(line, "Description: ") {
			currentItem.Description = strings.TrimPrefix(line, "Description: ")
		}
	}
	
	if currentItem.ID != "" {
		items = append(items, currentItem)
	}
	
	return items, nil
}

func main() {
	wf.Run(run)
}

func run() {
	// Use wf.Args() exactly like the fuzzy example
	query := ""
	if len(wf.Args()) > 0 {
		query = wf.Args()[0]
	}

	// Get environment and appropriate icon
	env, envIcon := getEnvironmentAndIcon()
	currentDefault := getCurrentDefaultEnv()

	// Check for environment switch commands
	if strings.HasPrefix(strings.ToLower(query), "env ") || strings.ToLower(query) == "env" {
		handleEnvironmentCommands(query, env, currentDefault)
		wf.SendFeedback()
		return
	}

	// Add debug item with environment info
	wf.NewItem(fmt.Sprintf("Query: '%s' [%s]", query, strings.ToUpper(env))).
		Subtitle(fmt.Sprintf("Current: %s | Default: %s | Type 'env' to switch", env, currentDefault)).
		Icon(envIcon).
		Valid(false)

	if query == "" {
		// Show current environment and switch option
		wf.NewItem(fmt.Sprintf("Debug Resources [%s]", strings.ToUpper(env))).
			Subtitle(fmt.Sprintf("Current: %s | Default: %s - Start typing to search", env, currentDefault)).
			Icon(envIcon).
			Valid(false)
		
		// Show environment switcher
		wf.NewItem("Switch Environment").
			Subtitle("Type 'env' to change default environment").
			Autocomplete("env ").
			Icon(aw.IconSettings).
			Valid(false)
		
		wf.SendFeedback()
		return
	}

	parts := strings.Fields(query)
	
	if len(parts) == 1 {
		term := strings.ToLower(parts[0])
		
		// Get open types
		openTypes, err := getOpenTypes()
		if err != nil {
			wf.NewItem("Error getting open types").
				Subtitle(err.Error()).
				Icon(aw.IconError).
				Valid(false)
		} else {
			// Add matching open types - prioritize prefix matches
			for _, openType := range openTypes {
				keyMatch := strings.HasPrefix(strings.ToLower(openType.Key), term) ||
						   strings.Contains(strings.ToLower(openType.Key), term)
				nameMatch := strings.HasPrefix(strings.ToLower(openType.Name), term) ||
							strings.Contains(strings.ToLower(openType.Name), term)
				
				if keyMatch || nameMatch {
					wf.NewItem(openType.Key).
						Subtitle(fmt.Sprintf("[%s] %s - %s", strings.ToUpper(env), openType.Name, openType.Description)).
						Arg(openType.Key + " ").
						Autocomplete(openType.Key + " ").
						Icon(envIcon).
						Valid(false)
				}
			}
		}
		
		// Try to get items for exact open-type
		items, err := getItemsForType(parts[0])
		if err == nil && len(items) > 0 {
			for _, item := range items {
				subtitle := item.Description
				if subtitle == "" {
					subtitle = item.Name
				}
				if subtitle == "" {
					subtitle = fmt.Sprintf("Open %s", item.ID)
				}
				
				wf.NewItem(fmt.Sprintf("%s %s", item.Type, item.ID)).
					Subtitle(fmt.Sprintf("[%s] %s", strings.ToUpper(env), subtitle)).
					Arg(fmt.Sprintf("%s %s", item.Type, item.ID)).
					Autocomplete(fmt.Sprintf("%s %s", item.Type, item.ID)).
					Icon(envIcon).
					Valid(true)
			}
		}
		
	} else if len(parts) >= 2 {
		// Two or more terms
		openType := parts[0]
		itemID := parts[1]
		
		items, err := getItemsForType(openType)
		var foundItem *DebugItem
		
		if err == nil {
			for _, item := range items {
				if item.ID == itemID {
					foundItem = &item
					break
				}
			}
		}
		
		subtitle := fmt.Sprintf("Open %s %s (direct input)", openType, itemID)
		if foundItem != nil {
			if foundItem.Description != "" {
				subtitle = foundItem.Description
			} else if foundItem.Name != "" {
				subtitle = foundItem.Name
			} else {
				subtitle = fmt.Sprintf("Open %s", itemID)
			}
		}
		
		wf.NewItem(fmt.Sprintf("%s %s", openType, itemID)).
			Subtitle(fmt.Sprintf("[%s] %s", strings.ToUpper(env), subtitle)).
			Arg(fmt.Sprintf("%s %s", openType, itemID)).
			Autocomplete(fmt.Sprintf("%s %s", openType, itemID)).
			Icon(envIcon).
			Valid(true)
	}

	wf.SendFeedback()
}