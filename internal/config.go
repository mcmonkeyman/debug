package internal

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type Config struct {
	DefaultEnv string              `yaml:"default_env"`
	OpenTypes  map[string]OpenType `yaml:"open_types"`
}

type OpenType struct {
	Name        string            `yaml:"name"`
	Description string            `yaml:"description"`
	URLs        map[string]string `yaml:"urls"` // env -> URL template
	Items       []OpenItem        `yaml:"items,omitempty"`
}

type OpenItem struct {
	ID          string `yaml:"id"`
	Name        string `yaml:"name,omitempty"`
	Description string `yaml:"description,omitempty"`
}

func LoadConfig(configPath string) (*Config, error) {
	if configPath == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("failed to get home directory: %w", err)
		}
		configPath = filepath.Join(home, ".config", "debug", "config.yaml")
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return createDefaultConfig(configPath)
		}
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return &config, nil
}

func createDefaultConfig(configPath string) (*Config, error) {
	config := &Config{
		DefaultEnv: "dev",
		OpenTypes: map[string]OpenType{
			"subscription": {
				Name:        "Subscription",
				Description: "Open subscription pages by ID",
				URLs: map[string]string{
					"dev": "https://dev.example.com/subscriptions/{id}",
					"qa":  "https://qa.example.com/subscriptions/{id}",
				},
				Items: []OpenItem{
					{ID: "sub-123", Name: "Main Subscription", Description: "Primary subscription dashboard"},
					{ID: "sub-456", Name: "Analytics Sub", Description: "Analytics subscription view"},
				},
			},
			"project": {
				Name:        "Project", 
				Description: "Open project pages by ID",
				URLs: map[string]string{
					"dev": "https://dev.example.com/projects/{id}",
					"qa":  "https://qa.example.com/projects/{id}",
				},
				Items: []OpenItem{
					{ID: "proj-789", Name: "Alpha Project", Description: "Main development project"},
				},
			},
			"user": {
				Name:        "User",
				Description: "Open user profiles by ID",
				URLs: map[string]string{
					"dev": "https://dev.example.com/users/{id}",
					"qa":  "https://qa.example.com/users/{id}",
				},
				Items: []OpenItem{
					{ID: "user-001", Name: "Test User", Description: "Primary test user account"},
				},
			},
		},
	}

	if err := os.MkdirAll(filepath.Dir(configPath), 0755); err != nil {
		return nil, fmt.Errorf("failed to create config directory: %w", err)
	}

	data, err := yaml.Marshal(config)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal default config: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return nil, fmt.Errorf("failed to write default config: %w", err)
	}

	return config, nil
}

func (c *Config) GetURL(openType, itemID, env string) (string, error) {
	if env == "" {
		env = c.DefaultEnv
	}
	
	ot, exists := c.OpenTypes[openType]
	if !exists {
		return "", fmt.Errorf("open-type '%s' not found", openType)
	}
	
	urlTemplate, exists := ot.URLs[env]
	if !exists {
		urlTemplate, exists = ot.URLs[c.DefaultEnv]
		if !exists {
			return "", fmt.Errorf("no URL template found for open-type '%s' in environment '%s'", openType, env)
		}
	}
	
	// Replace {id} placeholder with actual ID
	url := strings.Replace(urlTemplate, "{id}", itemID, -1)
	return url, nil
}

func (c *Config) GetOpenTypes() []string {
	var types []string
	for key := range c.OpenTypes {
		types = append(types, key)
	}
	return types
}

func (c *Config) GetItemsForType(openType string) []OpenItem {
	if ot, exists := c.OpenTypes[openType]; exists {
		return ot.Items
	}
	return []OpenItem{}
}