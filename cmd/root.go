package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var cmdPrint = &cobra.Command{
	Use:   "print [string to print]",
	Short: "Print anything to the screen",
	Long: `print is for printing anything back to the screen.
For many years people have printed back to the screen.`,
	Args: cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Print: " + strings.Join(args, " "))
		fmt.Println(args[0])
	},
}

var rootCmd = &cobra.Command{
	Use:   "create-from-template",
	Short: "Create a project from a template",
	Long:  "Create a project from a template",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Generating project template")
		fmt.Println(args)
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(cmdPrint)
	rootCmd.AddCommand(cmdCreate)
}
