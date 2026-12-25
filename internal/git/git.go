package git

import (
	"bytes"
	"os/exec"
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

func HooksDir() (string, error) {
	root, err := RepoRoot()
	if err != nil {
		return "", err
	}
	return root + "/.git/hooks", nil
}
