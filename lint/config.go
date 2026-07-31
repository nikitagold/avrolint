package lint

import (
	"os"

	"gopkg.in/yaml.v3"
)

// PluginConfig describes a third-party rule package to compile into the binary.
// The package at Import must export a Register(*Registry) function.
type PluginConfig struct {
	Module  string `yaml:"module"`           // Go module path, e.g. "github.com/acme/avro-rules"
	Import  string `yaml:"import,omitempty"` // import path of the Register func; defaults to Module
	Version string `yaml:"version"`          // module version, e.g. "v1.2.0"
}

// ImportPath returns the effective import path (falls back to Module).
func (p PluginConfig) ImportPath() string {
	if p.Import != "" {
		return p.Import
	}
	return p.Module
}

// Config is the parsed representation of the lint section in avro.yaml.
type Config struct {
	Presets    []string // e.g. ["STANDARD", "COMPATIBILITY"]
	Except     []string // rule IDs to exclude
	Rules      map[string]RuleConfig
	Ignore     []string            // glob patterns for files to skip entirely
	IgnoreOnly map[string][]string // ruleID → []glob: skip rule for matching files only
	Plugins    []PluginConfig      // third-party rule packages (used by "avrolint custom")
}

// LoadConfig reads and parses an avro.yaml file.
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var raw yamlFile
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, err
	}

	cfg := &Config{
		Presets:    raw.Lint.Presets,
		Except:     raw.Lint.Except,
		Rules:      raw.Lint.Rules,
		Ignore:     raw.Lint.Ignore,
		IgnoreOnly: raw.Lint.IgnoreOnly,
		Plugins:    raw.Lint.Plugins,
	}

	if len(cfg.Presets) == 0 {
		cfg.Presets = []string{PresetStandard.String()}
	}
	if cfg.Rules == nil {
		cfg.Rules = make(map[string]RuleConfig)
	}
	if cfg.IgnoreOnly == nil {
		cfg.IgnoreOnly = make(map[string][]string)
	}

	return cfg, nil
}

// DefaultConfig returns the config used when no avro.yaml is present.
func DefaultConfig() *Config {
	return &Config{
		Presets:    []string{PresetStandard.String()},
		Rules:      make(map[string]RuleConfig),
		IgnoreOnly: make(map[string][]string),
	}
}

// yamlFile mirrors the avro.yaml structure for unmarshalling.
type yamlFile struct {
	Version string   `yaml:"version"`
	Lint    yamlLint `yaml:"lint"`
}

type yamlLint struct {
	Presets    []string              `yaml:"presets"`
	Except     []string              `yaml:"except"`
	Rules      map[string]RuleConfig `yaml:"rules"`
	Ignore     []string              `yaml:"ignore"`
	IgnoreOnly map[string][]string   `yaml:"ignore_only"`
	Plugins    []PluginConfig        `yaml:"plugins"`
}
