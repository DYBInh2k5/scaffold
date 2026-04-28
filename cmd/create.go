package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/user/scaffold/internal/config"
	"github.com/user/scaffold/internal/scaffold"
	"github.com/user/scaffold/internal/template"
)

var (
	templateName string
	varFlags     []string
)

var createCmd = &cobra.Command{
	Use:   "create <project-name>",
	Short: "Create a new project from a template",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		projectName := args[0]

		// Load config
		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		// Find template
		tmpl, ok := cfg.FindTemplate(templateName)
		if !ok {
			return fmt.Errorf("template %q not found. Use 'scaffold list' to see available templates", templateName)
		}

		// Load template definition
		def, err := template.Load(tmpl.Path)
		if err != nil {
			return fmt.Errorf("failed to load template definition: %w", err)
		}

		// Parse --var flags into map
		provided := scaffold.Variables{"project_name": projectName}
		for _, v := range varFlags {
			parts := strings.SplitN(v, "=", 2)
			if len(parts) != 2 {
				return fmt.Errorf("invalid variable format %q, expected key=value", v)
			}
			provided[parts[0]] = parts[1]
		}

		// Collect missing variables interactively
		fmt.Printf("🔧 Creating project \"%s\" from template \"%s\"...\n", projectName, templateName)
		vars, err := scaffold.CollectVariables(def.Variables, provided)
		if err != nil {
			return err
		}

		// Check destination doesn't already exist
		if _, err := os.Stat(projectName); err == nil {
			return fmt.Errorf("directory %q already exists", projectName)
		}

		// Generate project
		if err := scaffold.Generate(def, projectName, vars); err != nil {
			return err
		}

		fmt.Printf("\n✅ Project \"%s\" created successfully!\n", projectName)
		return nil
	},
}

func init() {
	createCmd.Flags().StringVarP(&templateName, "template", "t", "", "Template name to use (required)")
	createCmd.Flags().StringArrayVar(&varFlags, "var", []string{}, "Variables in key=value format (can be repeated)")
	createCmd.MarkFlagRequired("template")
}
