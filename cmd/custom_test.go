package cmd

import (
	"bytes"
	"strings"
	"testing"

	"github.com/nikitagold/avrolint/lint"
)

// Tests for the "avrolint custom" command — specifically the code generation
// step. We verify the generated Go source and go.mod without running go build,
// keeping these tests fast and dependency-free.

// --- main.go generation --------------------------------------------------

func TestWriteMain_ContainsImportForEachPlugin(t *testing.T) {
	// Every plugin must be imported so its Register function is reachable.
	// The import alias (plugin0, plugin1, ...) avoids name collisions.
	plugins := []lint.PluginConfig{
		{Module: "github.com/acme/rules-a", Version: "v1.0.0"},
		{Module: "github.com/acme/rules-b", Import: "github.com/acme/rules-b/plugin", Version: "v2.0.0"},
	}

	var buf bytes.Buffer
	if err := mainTmpl.Execute(&buf, map[string]any{"Plugins": plugins}); err != nil {
		t.Fatalf("template execute: %v", err)
	}
	out := buf.String()

	if !strings.Contains(out, `plugin0 "github.com/acme/rules-a"`) {
		t.Errorf("missing import for plugin0; output:\n%s", out)
	}
	if !strings.Contains(out, `plugin1 "github.com/acme/rules-b/plugin"`) {
		t.Errorf("missing import for plugin1 with explicit import path; output:\n%s", out)
	}
}

func TestWriteMain_CallsRegisterForEachPlugin(t *testing.T) {
	// Every plugin's Register function must be passed to ExecuteWithPlugins.
	// A missing entry means the plugin's rules are silently never registered.
	plugins := []lint.PluginConfig{
		{Module: "github.com/acme/rules-a", Version: "v1.0.0"},
		{Module: "github.com/acme/rules-b", Version: "v1.0.0"},
	}

	var buf bytes.Buffer
	if err := mainTmpl.Execute(&buf, map[string]any{"Plugins": plugins}); err != nil {
		t.Fatalf("template execute: %v", err)
	}
	out := buf.String()

	if !strings.Contains(out, "plugin0.Register") {
		t.Errorf("missing plugin0.Register call; output:\n%s", out)
	}
	if !strings.Contains(out, "plugin1.Register") {
		t.Errorf("missing plugin1.Register call; output:\n%s", out)
	}
}

func TestWriteMain_CallsExecuteWithPlugins(t *testing.T) {
	// The generated binary must use ExecuteWithPlugins, not Execute.
	// Execute ignores the plugin slice — using it would silently drop all plugins.
	var buf bytes.Buffer
	if err := mainTmpl.Execute(&buf, map[string]any{"Plugins": []lint.PluginConfig{}}); err != nil {
		t.Fatalf("template execute: %v", err)
	}
	out := buf.String()

	if !strings.Contains(out, "cmd.ExecuteWithPlugins") {
		t.Errorf("generated main must call ExecuteWithPlugins, not Execute; output:\n%s", out)
	}
}

// --- go.mod generation ---------------------------------------------------

func TestWriteGoMod_ContainsRequireForEachPlugin(t *testing.T) {
	// Each plugin must appear in the require block so go mod tidy does not
	// remove it and go build can resolve the module.
	plugins := []lint.PluginConfig{
		{Module: "github.com/acme/rules", Version: "v1.0.0"},
		{Module: "github.com/other/rules", Version: "v0.3.1"},
	}

	var buf bytes.Buffer
	err := goModTmpl.Execute(&buf, map[string]any{
		"AvrolintRequire": "github.com/nikitagold/avrolint v0.1.0",
		"AvrolintModule":  "github.com/nikitagold/avrolint",
		"ReplaceDir":      "",
		"Plugins":         plugins,
	})
	if err != nil {
		t.Fatalf("template execute: %v", err)
	}
	out := buf.String()

	if !strings.Contains(out, "github.com/acme/rules v1.0.0") {
		t.Errorf("go.mod must require plugin module; output:\n%s", out)
	}
	if !strings.Contains(out, "github.com/other/rules v0.3.1") {
		t.Errorf("go.mod must require second plugin module; output:\n%s", out)
	}
}

func TestWriteGoMod_AddReplaceDirectiveForDevelopmentBuilds(t *testing.T) {
	// When avrolint itself is a development (unreleased) build, the generated
	// module cannot resolve github.com/nikitagold/avrolint from the module proxy.
	// A replace directive pointing to the local source is added automatically.
	var buf bytes.Buffer
	err := goModTmpl.Execute(&buf, map[string]any{
		"AvrolintRequire": "github.com/nikitagold/avrolint v0.0.0",
		"AvrolintModule":  "github.com/nikitagold/avrolint",
		"ReplaceDir":      "/home/user/src/avro",
		"Plugins":         []lint.PluginConfig{},
	})
	if err != nil {
		t.Fatalf("template execute: %v", err)
	}
	out := buf.String()

	if !strings.Contains(out, "replace github.com/nikitagold/avrolint") {
		t.Errorf("development build must include replace directive; output:\n%s", out)
	}
	if !strings.Contains(out, "/home/user/src/avro") {
		t.Errorf("replace directive must point to the local source path; output:\n%s", out)
	}
}

func TestWriteGoMod_NoReplaceDirectiveForReleasedBuilds(t *testing.T) {
	// Released binaries resolve via the module proxy — no replace needed.
	// An unnecessary replace directive would break builds on other machines.
	var buf bytes.Buffer
	err := goModTmpl.Execute(&buf, map[string]any{
		"AvrolintRequire": "github.com/nikitagold/avrolint v0.1.0",
		"AvrolintModule":  "github.com/nikitagold/avrolint",
		"ReplaceDir":      "", // empty = released build
		"Plugins":         []lint.PluginConfig{},
	})
	if err != nil {
		t.Fatalf("template execute: %v", err)
	}
	out := buf.String()

	if strings.Contains(out, "replace") {
		t.Errorf("released build must not contain a replace directive; output:\n%s", out)
	}
}
