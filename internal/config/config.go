package config

import (
	"encoding/json"
	"os"
)

type Config struct {
	TodoFile            string `json:"todoFile"`
	PruneOnCommit       bool   `json:"pruneOnCommit"`
	AutoCommitMessage   bool   `json:"autoCommitMessage"`
	CommitPrefix        string `json:"commitPrefix"`
	RemoveEmptyHeadings bool   `json:"removeEmptyHeadings"`
	LogCompleted        bool   `json:"logCompleted"`
	LogFile             string `json:"logFile"`
}

func Default() Config {
	return Config{
		TodoFile:            "TODO.md",
		PruneOnCommit:       true,
		AutoCommitMessage:   false,
		CommitPrefix:        "",
		RemoveEmptyHeadings: true,
		LogCompleted:        false,
		LogFile:             ".todo-log.md",
	}
}

func Load(path string) (Config, error) {
	cfg := Default()
	if path == "" {
		path = ".todorc.json"
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return cfg, err
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, err
	}
	return cfg, nil
}

func Save(path string, cfg Config) error {
	if path == "" {
		path = ".todorc.json"
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0644)
}
