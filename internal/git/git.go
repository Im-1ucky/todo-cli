package git

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"strings"
)

func RepoRoot() (string, error) {
	cmd := exec.Command("git", "rev-parse", "--show-toplevel")
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return "", err
	}
	return strings.TrimSpace(out.String()), nil
}

func Add(path string) error {
	cmd := exec.Command("git", "add", path)
	return cmd.Run()
}

func ShortHash() (string, error) {
	cmd := exec.Command("git", "rev-parse", "--short", "HEAD")
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return "", err
	}
	return strings.TrimSpace(out.String()), nil
}

func CommitSubject(ref string) (string, error) {
	if ref == "" {
		ref = "HEAD"
	}
	cmd := exec.Command("git", "log", "-1", "--pretty=%s", ref)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return "", err
	}
	return strings.TrimSpace(out.String()), nil
}

func HooksDir() (string, error) {
	cmd := exec.Command("git", "rev-parse", "--git-path", "hooks")
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err == nil {
		p := strings.TrimSpace(out.String())
		if p != "" {
			if filepath.IsAbs(p) {
				return p, nil
			}
			root, err := RepoRoot()
			if err == nil {
				return filepath.Join(root, p), nil
			}
			return p, nil
		}
	}

	root, err := RepoRoot()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, ".git", "hooks"), nil
}

// GitPath resolves the repository-local path for a git dir entry (e.g. TODO_PENDING),
// using `git rev-parse --git-path` so worktrees and custom git dirs work correctly.
// Falls back to <root>/.git/<name> if the git command fails.
func GitPath(name string) (string, error) {
	cmd := exec.Command("git", "rev-parse", "--git-path", name)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err == nil {
		p := strings.TrimSpace(out.String())
		if p != "" {
			if filepath.IsAbs(p) {
				return p, nil
			}
			root, err := RepoRoot()
			if err == nil {
				return filepath.Join(root, p), nil
			}
			return p, nil
		}
	}

	root, err := RepoRoot()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, ".git", name), nil
}
