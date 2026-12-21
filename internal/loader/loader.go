package loader

import (
	"fmt"
	"os"

	"github.com/DanielFasel/sporecaster/internal/spore"
	"gopkg.in/yaml.v3"
)

func Load(path string) (*spore.Spore, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}

	var s spore.Spore
	if err := yaml.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", path, err)
	}
	if s.App == "" {
		return nil, fmt.Errorf("%s: app is required", path)
	}
	if s.Language == "" {
		return nil, fmt.Errorf("%s: language is required", path)
	}
	return &s, nil
}
