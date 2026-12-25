package cmd

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Im-1ucky/todo-cli/internal/config"
	"github.com/Im-1ucky/todo-cli/internal/git"
	"github.com/spf13/cobra"
)

var forceInit bool

//go:embed todo.md
var defaultTodoTemplate string

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize TODO.md, .todorc.json, and git hooks",
	RunE: func(cmd *cobra.Command, args []string) error {
		root, err := git.RepoRoot()
		if err != nil {
			root = "."
		}

		todoFile := filepath.Join(root, "TODO.md")
		rcPath := filepath.Join(root, ".todorc.json")

		// Create TODO.md if missing or force
		if _, err := os.Stat(todoFile); os.IsNotExist(err) || forceInit {
			if err := os.WriteFile(todoFile, []byte(defaultTodoTemplate), 0644); err != nil {
				return fmt.Errorf("failed to write %s: %w", todoFile, err)
			}
			fmt.Printf("Created %s\n", todoFile)
		} else {
			fmt.Printf("%s already exists (use --force to overwrite)\n", todoFile)
		}

		// Create .todorc.json if missing or force
		if _, err := os.Stat(rcPath); os.IsNotExist(err) || forceInit {
			if err := config.Save(rcPath, config.Default()); err != nil {
				return fmt.Errorf("failed to write .todorc.json: %w", err)
			}
			fmt.Println("Created .todorc.json")
		} else {
			fmt.Println(".todorc.json already exists (use --force to overwrite)")
		}

		// Also install git hooks
		if err := installAllHooks(); err != nil {
			return fmt.Errorf("failed to install git hooks: %w", err)
		}

		fmt.Println("Initialized successfully!")
		return nil
	},
}

func init() {
	initCmd.Flags().BoolVarP(&forceInit, "force", "f", false, "Overwrite existing configuration and todo files")
	rootCmd.AddCommand(initCmd)
}
