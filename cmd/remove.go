package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/user/scaffold/internal/config"
)

var removeCmd = &cobra.Command{
	Use:   "remove <name>",
	Short: "Remove a registered template",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]

		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		if !cfg.RemoveTemplate(name) {
			return fmt.Errorf("template %q not found", name)
		}

		if err := config.Save(cfg); err != nil {
			return fmt.Errorf("failed to save config: %w", err)
		}

		fmt.Printf("✅ Template \"%s\" removed\n", name)
		return nil
	},
}
