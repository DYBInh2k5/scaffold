package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/user/scaffold/internal/config"
	"github.com/user/scaffold/internal/template"
)

var addDescription string

var addCmd = &cobra.Command{
	Use:   "add <name> <path>",
	Short: "Register a template from a local directory",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		templatePath := args[1]

		// Resolve absolute path
		absPath, err := filepath.Abs(templatePath)
		if err != nil {
			return fmt.Errorf("failed to resolve path: %w", err)
		}

		// Check directory exists
		info, err := os.Stat(absPath)
		if err != nil {
			return fmt.Errorf("path %q does not exist", templatePath)
		}
		if !info.IsDir() {
			return fmt.Errorf("path %q is not a directory", templatePath)
		}

		// Validate template.yaml exists
		if _, err := template.Load(absPath); err != nil {
			return fmt.Errorf("invalid template: %w\nMake sure %s contains a template.yaml file", err, templatePath)
		}

		// Load and update config
		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		cfg.AddTemplate(config.Template{
			Name:        name,
			Path:        absPath,
			Description: addDescription,
		})

		if err := config.Save(cfg); err != nil {
			return fmt.Errorf("failed to save config: %w", err)
		}

		fmt.Printf("✅ Template \"%s\" registered from %s\n", name, absPath)
		return nil
	},
}

func init() {
	addCmd.Flags().StringVarP(&addDescription, "description", "d", "", "Optional description for the template")
}
