package cmd

import (
	"bufio"
	"encoding/json"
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

		root, err := git.RepoRoot()
		if err != nil {
			root = "."
		}

		rcPath := filepath.Join(root, ".todorc.json")
		cfg, err := config.Load(rcPath)
		if err != nil {
			cfg = config.Default()
		}

		pendingPath, err := git.GitPath("TODO_PENDING")
		if err != nil {
			pendingPath = filepath.Join(root, ".git", "TODO_PENDING")
		}

		switch hookName {
		case "pre-commit":
			todoPath := filepath.Join(root, cfg.TodoFile)
			contentBytes, err := os.ReadFile(todoPath)
			if err != nil {
				return nil
			}

			res := parser.ParseAndPrune(string(contentBytes), cfg.RemoveEmptyHeadings)
			if len(res.CheckedItems) > 0 {
				pendingData, err := json.Marshal(res.CheckedItems)
				if err == nil {
					_ = os.WriteFile(pendingPath, pendingData, 0644)
				}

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

			var items []parser.CheckedTask
			if err := json.Unmarshal(pendingData, &items); err != nil {
				return nil
			}

			var validTasks []string
			for _, item := range items {
				if strings.TrimSpace(item.Text) != "" {
					validTasks = append(validTasks, strings.TrimSpace(item.Text))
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

			var items []parser.CheckedTask
			if err := json.Unmarshal(pendingData, &items); err != nil {
				return nil
			}

			if len(items) == 0 {
				return nil
			}

			hash, err := git.ShortHash()
			if err != nil {
				hash = "HEAD"
			}

			subject, err := git.CommitSubject("HEAD")
			if err != nil {
				subject = "Commit"
			}

			entry := formatPostCommitLog(items, hash, subject)
			if entry == "" {
				return nil
			}

			logPath := filepath.Join(root, cfg.LogFile)
			existingContent := ""
			if data, err := os.ReadFile(logPath); err == nil {
				existingContent = string(data)
			}

			var finalLog string
			if strings.TrimSpace(existingContent) == "" {
				finalLog = entry
			} else {
				finalLog = strings.TrimRight(entry, "\n") + "\n\n" + strings.TrimLeft(existingContent, "\n")
			}

			_ = os.WriteFile(logPath, []byte(finalLog), 0644)

		case "post-rewrite":
			if len(hookArgs) == 0 {
				return nil
			}
			reason := hookArgs[0]
			if reason != "amend" && reason != "rebase" {
				return nil
			}

			if !cfg.LogCompleted {
				return nil
			}

			logPath := filepath.Join(root, cfg.LogFile)
			if _, err := os.Stat(logPath); os.IsNotExist(err) {
				return nil
			}

			type hashPair struct {
				oldHash string
				newHash string
			}
			var pairs []hashPair
			scanner := bufio.NewScanner(os.Stdin)
			for scanner.Scan() {
				line := strings.TrimSpace(scanner.Text())
				if line == "" {
					continue
				}
				fields := strings.Fields(line)
				if len(fields) >= 2 {
					pairs = append(pairs, hashPair{
						oldHash: fields[0],
						newHash: fields[1],
					})
				}
			}

			if len(pairs) == 0 {
				return nil
			}

			logBytes, err := os.ReadFile(logPath)
			if err != nil {
				return nil
			}
			logContent := string(logBytes)
			changed := false

			for _, p := range pairs {
				oldShort := p.oldHash
				if len(oldShort) > 7 {
					oldShort = oldShort[:7]
				}
				newShort := p.newHash
				if len(newShort) > 7 {
					newShort = newShort[:7]
				}

				newSubject, _ := git.CommitSubject(p.newHash)
				if newSubject == "" {
					newSubject = "Commit"
				}

				newLogContent := updateRewriteHeading(logContent, oldShort, newShort, newSubject)
				if newLogContent != logContent {
					logContent = newLogContent
					changed = true
				}
			}

			if changed {
				_ = os.WriteFile(logPath, []byte(logContent), 0644)
			}
		}

		return nil
	},
}

// formatPostCommitLog groups tasks by section (first-seen order) and formats
// a log entry under a commit heading. Tasks with empty text are skipped;
// tasks with no section are listed directly under the commit heading.
func formatPostCommitLog(items []parser.CheckedTask, hash, subject string) string {
	type sectionGroup struct {
		Section string
		Tasks   []string
	}
	var groups []sectionGroup
	sectionMap := make(map[string]int)

	for _, item := range items {
		text := strings.TrimSpace(item.Text)
		if text == "" {
			continue
		}
		sec := item.Section
		idx, exists := sectionMap[sec]
		if !exists {
			sectionMap[sec] = len(groups)
			groups = append(groups, sectionGroup{Section: sec, Tasks: []string{text}})
		} else {
			groups[idx].Tasks = append(groups[idx].Tasks, text)
		}
	}

	if len(groups) == 0 {
		return ""
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("## `%s` — %s\n", hash, subject))
	for _, g := range groups {
		if g.Section != "" {
			sb.WriteString(fmt.Sprintf("### %s\n", g.Section))
		}
		for _, t := range g.Tasks {
			sb.WriteString(fmt.Sprintf("- [x] %s\n", t))
		}
	}
	return sb.String()
}

func updateRewriteHeading(content, oldShort, newShort, newSubject string) string {
	lines := strings.Split(content, "\n")
	var updated []string
	for _, line := range lines {
		if strings.HasPrefix(line, "## `"+oldShort) {
			line = fmt.Sprintf("## `%s` — %s", newShort, newSubject)
			updated = append(updated, line)
			continue
		}

		idx := strings.Index(line, "(`"+oldShort)
		if idx != -1 {
			closeParen := strings.Index(line[idx:], ")")
			if closeParen != -1 {
				endIdx := idx + closeParen + 1
				oldSub := line[idx:endIdx]
				newSub := fmt.Sprintf("(`%s`)", newShort)
				line = strings.Replace(line, oldSub, newSub, 1)
			}
		}
		updated = append(updated, line)
	}
	return strings.Join(updated, "\n")
}

func init() {
	rootCmd.AddCommand(internalHookCmd)
}
