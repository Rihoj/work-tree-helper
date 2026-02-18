package workspace

import (
	"encoding/json"
	"os"
	"path/filepath"

	"work-tree-helper/internal/model"
)

type Folder struct {
	Path string `json:"path"`
	Name string `json:"name,omitempty"`
}

type Workspace struct {
	Folders  []Folder       `json:"folders"`
	Settings map[string]any `json:"settings"`
}

func Write(path string, repos []model.Repo, branch string) error {
	folders := make([]Folder, 0, len(repos))
	for _, repo := range repos {
		path := filepath.ToSlash(filepath.Join(repo.Name+"-wt", branch))
		folders = append(folders, Folder{Path: path, Name: repo.Name})
	}

	workspace := Workspace{
		Folders:  folders,
		Settings: map[string]any{},
	}

	payload, err := json.MarshalIndent(workspace, "", "\t")
	if err != nil {
		return err
	}

	payload = append(payload, '\n')

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	return os.WriteFile(path, payload, 0o644)
}
