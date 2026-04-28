package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "scaffold",
	Short: "A CLI tool to manage and create projects from templates",
	Long: `scaffold helps you create project structures from predefined templates.

Examples:
  scaffold create my-app --template go-cli
  scaffold list
  scaffold add my-template ./path/to/template
  scaffold remove my-template`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(createCmd)
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(addCmd)
	rootCmd.AddCommand(removeCmd)
}
