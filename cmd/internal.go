package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Im-1ucky/todo-cli/internal/config"
	"github.com/Im-1ucky/todo-cli/internal/git"
	"github.com/Im-1ucky/todo-cli/internal/parser"
	"github.com/spf13/cobra"
)

var internalHookCmd = &cobra.Command{
	Use:    "_hook [name]",
	Hidden: true,
	Short:  "Internal git hook runner",
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return fmt.Errorf("missing hook name")
		}
		hookName := args[0]
		hookArgs := args[1:]

		cfg, err := config.Load(".todorc.json")
		if err != nil {
			cfg = config.Default()
		}

		root, err := git.RepoRoot()
		if err != nil {
			root = "."
		}

		pendingPath := filepath.Join(root, ".git", "TODO_PENDING")

		switch hookName {
		case "pre-commit":
			todoPath := filepath.Join(root, cfg.TodoFile)
			contentBytes, err := os.ReadFile(todoPath)
			if err != nil {
				return nil
			}

			res := parser.ParseAndPrune(string(contentBytes), cfg.RemoveEmptyHeadings)
			if len(res.CheckedTasks) > 0 {
				pendingContent := strings.Join(res.CheckedTasks, "\n") + "\n"
				_ = os.WriteFile(pendingPath, []byte(pendingContent), 0644)

				if cfg.PruneOnCommit {
					if err := os.WriteFile(todoPath, []byte(res.NewContent), 0644); err != nil {
						return fmt.Errorf("failed to update %s: %w", cfg.TodoFile, err)
					}
					_ = git.Add(cfg.TodoFile)
				}
			} else {
				_ = os.Remove(pendingPath)
			}

		case "prepare-commit-msg":
			if len(hookArgs) == 0 {
				return nil
			}
			msgFile := hookArgs[0]
			source := ""
			if len(hookArgs) > 1 {
				source = hookArgs[1]
			}

			skipSources := map[string]bool{
				"message": true,
				"merge":   true,
				"squash":  true,
				"commit":  true,
			}

			if !cfg.AutoCommitMessage || skipSources[source] {
				return nil
			}

			pendingData, err := os.ReadFile(pendingPath)
			if err != nil {
				return nil
			}

			tasks := strings.Split(strings.TrimSpace(string(pendingData)), "\n")
			var validTasks []string
			for _, t := range tasks {
				if strings.TrimSpace(t) != "" {
					validTasks = append(validTasks, strings.TrimSpace(t))
				}
			}

			if len(validTasks) == 0 {
				return nil
			}

			joined := strings.Join(validTasks, ", ")
			newMsg := cfg.CommitPrefix + joined

			origMsgBytes, _ := os.ReadFile(msgFile)
			finalMsg := newMsg + "\n\n" + string(origMsgBytes)
			_ = os.WriteFile(msgFile, []byte(finalMsg), 0644)

		case "post-commit":
			defer func() {
				_ = os.Remove(pendingPath)
			}()

			if !cfg.LogCompleted {
				return nil
			}

			pendingData, err := os.ReadFile(pendingPath)
			if err != nil {
				return nil
			}

			tasks := strings.Split(strings.TrimSpace(string(pendingData)), "\n")
			var validTasks []string
			for _, t := range tasks {
				if strings.TrimSpace(t) != "" {
					validTasks = append(validTasks, strings.TrimSpace(t))
				}
			}

			if len(validTasks) == 0 {
				return nil
			}

			hash, err := git.ShortHash()
			if err != nil {
				hash = "HEAD"
			}

			logPath := filepath.Join(root, cfg.LogFile)
			var logLines []string
			for _, task := range validTasks {
				logLines = append(logLines, fmt.Sprintf("- [x] %s (`%s`)", task, hash))
			}

			f, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
			if err != nil {
				return nil
			}
			defer f.Close()

			for _, line := range logLines {
				_, _ = f.WriteString(line + "\n")
			}
			_ = git.Add(cfg.LogFile)
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(internalHookCmd)
}
