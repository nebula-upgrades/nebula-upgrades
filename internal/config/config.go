package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

type Manager struct {
	Name    string `toml:"name"`
	Backend string `toml:"backend"`
	Enabled *bool  `toml:"enabled"`
}

func (m Manager) IsEnabled() bool {
	return m.Enabled == nil || *m.Enabled
}

type Config struct {
	Managers []Manager `toml:"manager"`
}

func configPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "nbl", "config.toml"), nil
}

func Load() (*Config, error) {
	path, err := configPath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}

	var cfg Config
	if _, err := toml.Decode(string(data), &cfg); err != nil {
		return nil, fmt.Errorf("file %s not valid: %w", path, err)
	}

	for i := range cfg.Managers {
		m := &cfg.Managers[i]
		if m.Name == "" {
			return nil, fmt.Errorf("file %s: a manager has not the name field", path)
		}
		if m.Backend == "" {
			m.Backend = m.Name
		}
	}

	return &cfg, nil
}
