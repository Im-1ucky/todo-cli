package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Im-1ucky/todo-cli/internal/git"
	"github.com/spf13/cobra"
)

var hookCmd = &cobra.Command{
	Use:   "hook",
	Short: "Manage git hooks for todo-cli",
}

var hookInstallCmd = &cobra.Command{
	Use:   "install",
	Short: "Install git hooks (pre-commit, prepare-commit-msg, post-commit)",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := installAllHooks(); err != nil {
			return err
		}
		fmt.Println("Git hooks installed successfully.")
		return nil
	},
}

var hookUninstallCmd = &cobra.Command{
	Use:   "uninstall",
	Short: "Uninstall git hooks managed by todo-cli",
	RunE: func(cmd *cobra.Command, args []string) error {
		hooksDir, err := git.HooksDir()
		if err != nil {
			return fmt.Errorf("not a git repository or failed to get hooks dir: %w", err)
		}

		hookNames := []string{"pre-commit", "prepare-commit-msg", "post-commit"}
		for _, name := range hookNames {
			path := filepath.Join(hooksDir, name)
			data, err := os.ReadFile(path)
			if err != nil {
				continue
			}
			if hasManagedMarker(string(data)) {
				if err := os.Remove(path); err != nil {
					return fmt.Errorf("failed to remove %s: %w", name, err)
				}
				fmt.Printf("Uninstalled %s hook\n", name)
			}
		}
		fmt.Println("Git hooks uninstalled successfully.")
		return nil
	},
}

func init() {
	hookCmd.AddCommand(hookInstallCmd)
	hookCmd.AddCommand(hookUninstallCmd)
	rootCmd.AddCommand(hookCmd)
}

const managedMarker = "# todo-cli-managed"

func hasManagedMarker(content string) bool {
	return len(content) > 0 && containsString(content, managedMarker)
}

func containsString(s, substr string) bool {
	return len(s) >= len(substr) && searchStr(s, substr)
}

func searchStr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func installAllHooks() error {
	hooksDir, err := git.HooksDir()
	if err != nil {
		return fmt.Errorf("not a git repository: %w", err)
	}

	if err := os.MkdirAll(hooksDir, 0755); err != nil {
		return err
	}

	hookNames := []string{"pre-commit", "prepare-commit-msg", "post-commit"}
	for _, name := range hookNames {
		path := filepath.Join(hooksDir, name)
		
		if data, err := os.ReadFile(path); err == nil {
			if !hasManagedMarker(string(data)) {
				fmt.Printf("Warning: %s hook already exists and is not managed by todo-cli. Skipping.\n", name)
				continue
			}
		}

		script := fmt.Sprintf("#!/bin/sh\n%s\n# Do not edit manually. Managed by todo-cli.\nif command -v todo >/dev/null 2>&1; then\n    exec todo _hook %s \"$@\"\nelif command -v todo-cli >/dev/null 2>&1; then\n    exec todo-cli _hook %s \"$@\"\nelse\n    exec ./todo-cli _hook %s \"$@\"\nfi\n", managedMarker, name, name, name)

		if err := os.WriteFile(path, []byte(script), 0755); err != nil {
			return fmt.Errorf("failed to write hook %s: %w", name, err)
		}
		fmt.Printf("Installed %s hook\n", name)
	}
	return nil
}
