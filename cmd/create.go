package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"project-init-cli/utils"

	"github.com/spf13/cobra"
)

var cmdCreate = &cobra.Command{
	Use:   "create-template template [dir-name]",
	Short: "Create a project from a template",
	Long:  "Create a project from a template",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Creating project of template", args[0], "in dir", args[1])

		templateDir := args[0]

		// validate template
		wd, _ := os.Getwd()
		templatePath := filepath.Join(wd, "templates", templateDir)
		exists, err := utils.Exists(templatePath)

		if err != nil {
			fmt.Println("An error occured: %w", err)
			return
		}

		if !exists {
			fmt.Println(templateDir, "is invalid template name")
			return
		}

		// // mkdir
		dirName := args[1]
		utils.CreateDir(dirName)

		// copy template
		if err := utils.CopyDir(templatePath, dirName); err != nil {
			fmt.Println("Copy failed:", err)
			return
		}
	},
}
