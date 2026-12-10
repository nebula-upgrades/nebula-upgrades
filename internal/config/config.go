package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

// Manager will describe a package manager in the configuration file
type Manager struct {
	Name    string `toml:"name"`
	Backend string `toml:"backend"`
	Enabled *bool  `toml:"enabled"`
}

// IsEnabled will tell if the manager is active è attivo. if "enabled" is null, the output will be true.
func (m Manager) IsEnabled() bool {
	return m.Enabled == nil || *m.Enabled
}

// Config is the file content.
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
