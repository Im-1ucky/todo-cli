package parser

import (
	"testing"
)

func TestParseAndPruneFlexibleCheckboxes(t *testing.T) {
	input := `# Project TODO

## Setup
-[x] Task 1
- [ x ] Task 2
-[ X ] Task 3
* [x] Task 4
-[] Task 5
- [] Task 6
    -[] Indented task
`

	res := ParseAndPrune(input, true)

	if len(res.CheckedItems) != 4 {
		t.Fatalf("Expected 4 checked items, got %d (%v)", len(res.CheckedItems), res.CheckedItems)
	}

	expectedChecked := []string{"Task 1", "Task 2", "Task 3", "Task 4"}
	for i, text := range expectedChecked {
		if res.CheckedItems[i].Text != text {
			t.Errorf("Expected checked item %d to be %q, got %q", i, text, res.CheckedItems[i].Text)
		}
	}

	expectedContent := `# Project TODO

## Setup
- [ ] Task 5
- [ ] Task 6
    - [ ] Indented task
`
	if res.NewContent != expectedContent {
		t.Errorf("Expected new content:\n%q\nGot:\n%q", expectedContent, res.NewContent)
	}
}
