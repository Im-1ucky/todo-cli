package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Im-1ucky/todo-cli/internal/git"
	"github.com/spf13/cobra"
)

var hookNames = []string{"pre-commit", "prepare-commit-msg", "post-commit", "post-rewrite"}

var hookCmd = &cobra.Command{
	Use:   "hook",
	Short: "Manage git hooks for todo-cli",
}

var hookInstallCmd = &cobra.Command{
	Use:   "install",
	Short: "Install git hooks (pre-commit, prepare-commit-msg, post-commit, post-rewrite)",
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
	return len(content) > 0 && strings.Contains(content, managedMarker)
}

func installAllHooks() error {
	hooksDir, err := git.HooksDir()
	if err != nil {
		return fmt.Errorf("not a git repository: %w", err)
	}

	if err := os.MkdirAll(hooksDir, 0755); err != nil {
		return err
	}

	execPath, err := os.Executable()
	if err != nil {
		execPath = "todo-cli"
	}

	for _, name := range hookNames {
		path := filepath.Join(hooksDir, name)
		
		if data, err := os.ReadFile(path); err == nil {
			if !hasManagedMarker(string(data)) {
				fmt.Printf("Warning: %s hook already exists and is not managed by todo-cli. Skipping.\n", name)
				continue
			}
		}

		script := fmt.Sprintf(`#!/bin/sh
%s
# Do not edit manually. Managed by todo-cli.
if command -v todo-cli >/dev/null 2>&1; then
    exec todo-cli _hook %s "$@"
elif [ -x "%s" ]; then
    exec "%s" _hook %s "$@"
else
    echo "todo-cli not found in PATH or at %s" >&2
    exit 1
fi
`, managedMarker, name, execPath, execPath, name, execPath)

		if err := os.WriteFile(path, []byte(script), 0755); err != nil {
			return fmt.Errorf("failed to write hook %s: %w", name, err)
		}
		fmt.Printf("Installed %s hook\n", name)
	}
	return nil
}
