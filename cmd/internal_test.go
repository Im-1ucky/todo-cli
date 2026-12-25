package cmd

import (
	"testing"

	"github.com/Im-1ucky/todo-cli/internal/parser"
)

func TestUpdateRewriteHeading(t *testing.T) {
	logContent := "## `abcdef1` — old message\n### Setup\n- [x] Task 1\n- [x] Task 2 (`abcdef1`)\n"

	updated := updateRewriteHeading(logContent, "abcdef1", "fedcba9", "new message")
	expected := "## `fedcba9` — new message\n### Setup\n- [x] Task 1\n- [x] Task 2 (`fedcba9`)\n"
	if updated != expected {
		t.Errorf("Expected:\n%q\nGot:\n%q", expected, updated)
	}
}

func TestPostCommitLogFormatting(t *testing.T) {
	items := []parser.CheckedTask{
		{Section: "Setup", Text: "Configure repository"},
		{Section: "Setup", Text: "Install dependencies"},
		{Section: "Features", Text: "Implement parser"},
		{Section: "", Text: "Top level task"},
	}

	got := formatPostCommitLog(items, "1fbd80d", "feat: add section grouping")
	expected := "## `1fbd80d` — feat: add section grouping\n" +
		"### Setup\n" +
		"- [x] Configure repository\n" +
		"- [x] Install dependencies\n" +
		"### Features\n" +
		"- [x] Implement parser\n" +
		"- [x] Top level task\n"
	if got != expected {
		t.Errorf("Expected:\n%q\nGot:\n%q", expected, got)
	}
}

func TestPostCommitLogEmptyItems(t *testing.T) {
	if got := formatPostCommitLog(nil, "abc1234", "msg"); got != "" {
		t.Errorf("Expected empty output for no items, got %q", got)
	}
	if got := formatPostCommitLog([]parser.CheckedTask{{Section: "", Text: "   "}}, "abc1234", "msg"); got != "" {
		t.Errorf("Expected empty output for whitespace-only items, got %q", got)
	}
}
