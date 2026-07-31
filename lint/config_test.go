package lint

import (
	"os"
	"path/filepath"
	"testing"
)

// Tests for Config loading — YAML parsing and defaults.
// These document the exact config contract that avro.yaml authors rely on.

func TestDefaultConfig_UsesStandardPreset(t *testing.T) {
	// When no avro.yaml is present the tool runs with STANDARD.
	// This is documented in the spec and must be stable.
	cfg := DefaultConfig()

	if len(cfg.Presets) != 1 || cfg.Presets[0] != "STANDARD" {
		t.Errorf("default preset must be STANDARD, got %v", cfg.Presets)
	}
}

func TestLoadConfig_ParsesPresetsExceptAndRules(t *testing.T) {
	yaml := `
version: v1
lint:
  presets:
    - STANDARD
    - COMPATIBILITY
  except:
    - FILE_MATCH_RECORD_NAME
  rules:
    FIELD_NAMING_CONVENTION:
      style: snake_case
      severity: warning
`
	cfg := mustLoadConfigYAML(t, yaml)

	if len(cfg.Presets) != 2 {
		t.Fatalf("presets: got %v, want [STANDARD COMPATIBILITY]", cfg.Presets)
	}
	if cfg.Presets[0] != "STANDARD" || cfg.Presets[1] != "COMPATIBILITY" {
		t.Errorf("presets: got %v", cfg.Presets)
	}
	if len(cfg.Except) != 1 || cfg.Except[0] != "FILE_MATCH_RECORD_NAME" {
		t.Errorf("except: got %v", cfg.Except)
	}

	ruleCfg := cfg.Rules["FIELD_NAMING_CONVENTION"]
	if ruleCfg.GetString("style", "") != "snake_case" {
		t.Errorf("rule style: got %q, want snake_case", ruleCfg.GetString("style", ""))
	}
	if ruleCfg.GetString("severity", "") != "warning" {
		t.Errorf("rule severity: got %q, want warning", ruleCfg.GetString("severity", ""))
	}
}

func TestLoadConfig_EmptyPresetsDefaultsToStandard(t *testing.T) {
	// If the yaml file exists but omits presets, STANDARD is used.
	// This prevents a silently empty run when a user creates avro.yaml
	// with only rule overrides.
	yaml := `
version: v1
lint:
  rules:
    FIELD_NAMING_CONVENTION:
      style: snake_case
`
	cfg := mustLoadConfigYAML(t, yaml)

	if len(cfg.Presets) != 1 || cfg.Presets[0] != "STANDARD" {
		t.Errorf("empty presets must default to STANDARD, got %v", cfg.Presets)
	}
}

func TestLoadConfig_IgnoreAndIgnoreOnlyPatterns(t *testing.T) {
	yaml := `
version: v1
lint:
  ignore:
    - legacy/
    - schemas/old_event.avsc
  ignore_only:
    FILE_MATCH_RECORD_NAME:
      - generated/
`
	cfg := mustLoadConfigYAML(t, yaml)

	if len(cfg.Ignore) != 2 {
		t.Fatalf("ignore: got %v, want 2 entries", cfg.Ignore)
	}
	patterns, ok := cfg.IgnoreOnly["FILE_MATCH_RECORD_NAME"]
	if !ok {
		t.Fatal("ignore_only must contain FILE_MATCH_RECORD_NAME")
	}
	if len(patterns) != 1 || patterns[0] != "generated/" {
		t.Errorf("ignore_only[FILE_MATCH_RECORD_NAME]: got %v", patterns)
	}
}

func TestLoadConfig_PluginsAreParsed(t *testing.T) {
	yaml := `
version: v1
lint:
  plugins:
    - module: github.com/acme/avro-rules
      version: v1.2.0
    - module: github.com/acme/more-rules
      import: github.com/acme/more-rules/plugin
      version: v0.5.0
`
	cfg := mustLoadConfigYAML(t, yaml)

	if len(cfg.Plugins) != 2 {
		t.Fatalf("plugins: got %d, want 2", len(cfg.Plugins))
	}

	p0 := cfg.Plugins[0]
	if p0.Module != "github.com/acme/avro-rules" {
		t.Errorf("plugins[0].module: got %q", p0.Module)
	}
	if p0.Version != "v1.2.0" {
		t.Errorf("plugins[0].version: got %q", p0.Version)
	}

	p1 := cfg.Plugins[1]
	if p1.Import != "github.com/acme/more-rules/plugin" {
		t.Errorf("plugins[1].import: got %q", p1.Import)
	}
}

func TestPluginConfig_ImportPathFallsBackToModule(t *testing.T) {
	// When import is omitted, ImportPath() returns the module path.
	// This is the common case when the Register func lives at the module root.
	p := PluginConfig{Module: "github.com/acme/rules", Version: "v1.0.0"}
	if p.ImportPath() != "github.com/acme/rules" {
		t.Errorf("ImportPath() without import set: got %q, want module path", p.ImportPath())
	}

	// When import is set, ImportPath() returns it instead.
	p.Import = "github.com/acme/rules/plugin"
	if p.ImportPath() != "github.com/acme/rules/plugin" {
		t.Errorf("ImportPath() with import set: got %q, want import path", p.ImportPath())
	}
}

func TestLoadConfig_NonexistentFileReturnsError(t *testing.T) {
	_, err := LoadConfig("/nonexistent/avro.yaml")
	if err == nil {
		t.Error("loading a nonexistent config file must return an error")
	}
}

// mustLoadConfigYAML writes yaml to a temp file and loads it, failing the
// test on any error.
func mustLoadConfigYAML(t *testing.T, yaml string) *Config {
	t.Helper()
	path := filepath.Join(t.TempDir(), "avro.yaml")
	if err := os.WriteFile(path, []byte(yaml), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	return cfg
}
