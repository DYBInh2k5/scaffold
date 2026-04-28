package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "my-awesome-tool",
	Short: "A brief description of my-awesome-tool",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Hello from my-awesome-tool!")
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
