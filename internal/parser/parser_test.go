package parser

import (
	"testing"
)

func TestParseAndPrune(t *testing.T) {
	input := `# Project TODO

## Setup
- [x] Done setup
- [ ] Pending setup

## Features
- [X] Feature A
- [x] Feature B

## Empty Section
`

	res := ParseAndPrune(input, true)

	if len(res.CheckedTasks) != 3 {
		t.Fatalf("Expected 3 checked tasks, got %d (%v)", len(res.CheckedTasks), res.CheckedTasks)
	}

	expectedTasks := []string{"Done setup", "Feature A", "Feature B"}
	for i, task := range expectedTasks {
		if res.CheckedTasks[i] != task {
			t.Errorf("Expected task %d to be %q, got %q", i, task, res.CheckedTasks[i])
		}
	}

	expectedContent := `# Project TODO

## Setup
- [ ] Pending setup
`
	if res.NewContent != expectedContent {
		t.Errorf("Expected new content:\n%q\nGot:\n%q", expectedContent, res.NewContent)
	}
}

func TestNoCheckedTasks(t *testing.T) {
	input := `# TODO
- [ ] task 1
- [ ] task 2
`
	res := ParseAndPrune(input, true)
	if len(res.CheckedTasks) != 0 {
		t.Errorf("Expected 0 checked tasks, got %d", len(res.CheckedTasks))
	}
	if res.NewContent != input {
		t.Errorf("Expected unchanged content, got %q", res.NewContent)
	}
}

func TestCRLF(t *testing.T) {
	input := "# TODO\r\n- [x] task 1\r\n"
	res := ParseAndPrune(input, true)
	if len(res.CheckedTasks) != 1 || res.CheckedTasks[0] != "task 1" {
		t.Errorf("Failed to parse CRLF task: %v", res.CheckedTasks)
	}
}

func TestAsteriskTasks(t *testing.T) {
	input := `# TODO
* [x] asterisk task
`
	res := ParseAndPrune(input, true)
	if len(res.CheckedTasks) != 1 || res.CheckedTasks[0] != "asterisk task" {
		t.Errorf("Failed to parse asterisk task: %v", res.CheckedTasks)
	}
}
