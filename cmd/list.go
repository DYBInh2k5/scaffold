package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/user/scaffold/internal/config"
	"github.com/user/scaffold/internal/template"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all available templates",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		if len(cfg.Templates) == 0 {
			fmt.Println("No templates registered. Use 'scaffold add' to add one.")
			return nil
		}

		fmt.Printf("%-20s %-40s %s\n", "NAME", "DESCRIPTION", "PATH")
		fmt.Println(repeat("-", 80))

		for _, t := range cfg.Templates {
			desc := t.Description
			if desc == "" {
				// Try to load description from template.yaml
				if def, err := template.Load(t.Path); err == nil {
					desc = def.Description
				}
			}
			if desc == "" {
				desc = "-"
			}
			fmt.Printf("%-20s %-40s %s\n", t.Name, truncate(desc, 38), t.Path)
		}

		return nil
	},
}

func repeat(s string, n int) string {
	result := ""
	for i := 0; i < n; i++ {
		result += s
	}
	return result
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}
