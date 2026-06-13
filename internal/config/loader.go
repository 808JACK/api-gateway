package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Route struct {
	Path   string `yaml:"path"`
	Target string `yaml:"target"`
}

type Config struct {
	Routes []Route `yaml:"routes"`
}


func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("config: failed to read file %q: %w", path, err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("config: failed to parse YAML: %w", err)
	}

	if len(cfg.Routes) == 0 {
		return nil, fmt.Errorf("config: no routes defined in %q", path)
	}

	return &cfg, nil
}
