package config

import (
	"os"
	"testing"
)

func TestConfigLoadSave(t *testing.T) {
	tmpFile := "test_todorc.json"
	defer os.Remove(tmpFile)

	cfg := Default()
	cfg.AutoCommitMessage = true
	cfg.CommitPrefix = "feat: "

	if err := Save(tmpFile, cfg); err != nil {
		t.Fatalf("Failed to save config: %v", err)
	}

	loaded, err := Load(tmpFile)
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	if !loaded.AutoCommitMessage {
		t.Errorf("Expected AutoCommitMessage to be true")
	}
	if loaded.CommitPrefix != "feat: " {
		t.Errorf("Expected CommitPrefix 'feat: ', got %q", loaded.CommitPrefix)
	}
}

func TestConfigLoadMissing(t *testing.T) {
	cfg, err := Load("nonexistent_rc_file.json")
	if err != nil {
		t.Fatalf("Expected no error loading missing config, got %v", err)
	}
	if cfg.TodoFile != "TODO.md" {
		t.Errorf("Expected default TodoFile 'TODO.md', got %q", cfg.TodoFile)
	}
}
