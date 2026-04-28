package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Template represents a registered template entry
type Template struct {
	Name        string `json:"name"`
	Path        string `json:"path"`
	Description string `json:"description"`
}

// Config holds all registered templates
type Config struct {
	Templates []Template `json:"templates"`
}

func configDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(home, ".scaffold")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	return dir, nil
}

func configPath() (string, error) {
	dir, err := configDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.json"), nil
}

// Load reads the config from disk, returns empty config if not found
func Load() (*Config, error) {
	path, err := configPath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return &Config{}, nil
	}
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// Save writes the config to disk
func Save(cfg *Config) error {
	path, err := configPath()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// AddTemplate adds or updates a template in config
func (c *Config) AddTemplate(t Template) {
	for i, existing := range c.Templates {
		if existing.Name == t.Name {
			c.Templates[i] = t
			return
		}
	}
	c.Templates = append(c.Templates, t)
}

// RemoveTemplate removes a template by name, returns false if not found
func (c *Config) RemoveTemplate(name string) bool {
	for i, t := range c.Templates {
		if t.Name == name {
			c.Templates = append(c.Templates[:i], c.Templates[i+1:]...)
			return true
		}
	}
	return false
}

// FindTemplate finds a template by name
func (c *Config) FindTemplate(name string) (*Template, bool) {
	for _, t := range c.Templates {
		if t.Name == name {
			return &t, true
		}
	}
	return nil, false
}
