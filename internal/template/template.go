package template

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// FileEntry defines a file to be created inside the template
type FileEntry struct {
	Path    string `yaml:"path"`
	Content string `yaml:"content"`
}

// DirEntry defines a directory to be created
type DirEntry struct {
	Path string `yaml:"path"`
}

// TemplateDef is the template definition loaded from template.yaml
type TemplateDef struct {
	Name        string      `yaml:"name"`
	Description string      `yaml:"description"`
	Variables   []string    `yaml:"variables"`
	Dirs        []DirEntry  `yaml:"dirs"`
	Files       []FileEntry `yaml:"files"`
}

// Load reads a template.yaml from the given template directory
func Load(templateDir string) (*TemplateDef, error) {
	defPath := filepath.Join(templateDir, "template.yaml")
	data, err := os.ReadFile(defPath)
	if err != nil {
		return nil, err
	}

	var def TemplateDef
	if err := yaml.Unmarshal(data, &def); err != nil {
		return nil, err
	}
	return &def, nil
}
