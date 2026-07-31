package lint

import (
	"os"
	"path/filepath"
	"testing"
)

// Tests for Engine — file collection, ignore patterns, ignore_only, and
// severity mapping. These tests use alwaysViolatesRule so behaviour is
// observable without requiring real lint rules to be implemented.

// --- matchGlob -----------------------------------------------------------

// matchGlob is the internal path-matching primitive used by Engine to
// decide whether a file should be skipped. These tests document its contract.

func TestMatchGlob_DirectoryPatternMatchesFilesAtAnyDepth(t *testing.T) {
	// A pattern ending with "/" is treated as a directory name segment.
	// It matches any file whose path contains that directory, no matter
	// how deeply nested.
	tests := []struct {
		desc    string
		pattern string
		path    string
		want    bool
	}{
		{"file directly in matched dir", "legacy/", "legacy/foo.avsc", true},
		{"file nested inside matched dir", "legacy/", "schemas/legacy/foo.avsc", true},
		{"file in unrelated dir", "legacy/", "other/foo.avsc", false},
		{"dir name is a substring but not a segment", "leg/", "legacy/foo.avsc", false},
	}

	for _, tt := range tests {
		t.Run(tt.desc, func(t *testing.T) {
			if got := matchGlob(tt.pattern, tt.path); got != tt.want {
				t.Errorf("matchGlob(%q, %q) = %v, want %v", tt.pattern, tt.path, got, tt.want)
			}
		})
	}
}

func TestMatchGlob_GlobPatternMatchesOnFilenameAndFullPath(t *testing.T) {
	tests := []struct {
		desc    string
		pattern string
		path    string
		want    bool
	}{
		{"wildcard matches any .avsc filename", "*.avsc", "schemas/Foo.avsc", true},
		{"wildcard does not match non-.avsc", "*.avsc", "schemas/Foo.json", false},
		{"exact path matches", "schemas/old.avsc", "schemas/old.avsc", true},
		{"exact path does not match different file", "schemas/old.avsc", "schemas/new.avsc", false},
	}

	for _, tt := range tests {
		t.Run(tt.desc, func(t *testing.T) {
			if got := matchGlob(tt.pattern, tt.path); got != tt.want {
				t.Errorf("matchGlob(%q, %q) = %v, want %v", tt.pattern, tt.path, got, tt.want)
			}
		})
	}
}

// --- Engine.Run ignore ---------------------------------------------------

func TestEngine_IgnorePatternSkipsFileEntirely(t *testing.T) {
	// Files matching the ignore list produce zero violations regardless of
	// which rules are active. This is the global exclusion mechanism.
	dir := t.TempDir()
	writeSchema(t, dir, "legacy/OldEvent.avsc")
	writeSchema(t, dir, "current/NewEvent.avsc")

	reg := NewRegistry()
	reg.Register(RuleMeta{Rule: &alwaysViolatesRule{"ALWAYS"}, Preset: PresetStandard})

	cfg := &Config{
		Presets:    []string{"STANDARD"},
		Ignore:     []string{"legacy/"},
		Rules:      map[string]RuleConfig{},
		IgnoreOnly: map[string][]string{},
	}
	result, err := NewEngine(reg, cfg).Run([]string{
		filepath.Join(dir, "legacy/OldEvent.avsc"),
		filepath.Join(dir, "current/NewEvent.avsc"),
	})
	if err != nil {
		t.Fatal(err)
	}

	if result.FilesTotal != 1 {
		t.Errorf("ignored file must not be counted; FilesTotal = %d, want 1", result.FilesTotal)
	}
	if result.ErrorCount != 1 {
		t.Errorf("non-ignored file must produce 1 violation; ErrorCount = %d, want 1", result.ErrorCount)
	}
}

func TestEngine_IgnoreOnlyDisablesOneRuleForMatchedFiles(t *testing.T) {
	// ignore_only suppresses a specific rule for files matching a pattern,
	// while other rules and other files are unaffected.
	dir := t.TempDir()
	writeSchema(t, dir, "generated/AutoEvent.avsc")
	writeSchema(t, dir, "manual/ManualEvent.avsc")

	reg := NewRegistry()
	reg.Register(RuleMeta{Rule: &alwaysViolatesRule{"RULE_X"}, Preset: PresetStandard})

	cfg := &Config{
		Presets: []string{"STANDARD"},
		Rules:   map[string]RuleConfig{},
		IgnoreOnly: map[string][]string{
			"RULE_X": {"generated/"},
		},
	}
	result, err := NewEngine(reg, cfg).Run([]string{
		filepath.Join(dir, "generated/AutoEvent.avsc"),
		filepath.Join(dir, "manual/ManualEvent.avsc"),
	})
	if err != nil {
		t.Fatal(err)
	}

	// generated/ file: RULE_X is suppressed → 0 violations from that file
	// manual/ file: RULE_X runs normally → 1 violation
	if result.ErrorCount != 1 {
		t.Errorf("only manual file should produce a violation; ErrorCount = %d, want 1", result.ErrorCount)
	}
}

func TestEngine_SeverityFromConfigIsAppliedToViolations(t *testing.T) {
	// Violations inherit severity from the rule's config entry, not from the
	// rule itself. This lets teams downgrade noisy rules to warning or info.
	dir := t.TempDir()
	writeSchema(t, dir, "Foo.avsc")

	reg := NewRegistry()
	reg.Register(RuleMeta{Rule: &alwaysViolatesRule{"NOISY_RULE"}, Preset: PresetStandard})

	tests := []struct {
		severityInConfig string
		wantErrors       int
		wantWarnings     int
		wantInfo         int
	}{
		{"error", 1, 0, 0},
		{"warning", 0, 1, 0},
		{"info", 0, 0, 1},
	}

	for _, tt := range tests {
		t.Run("severity:"+tt.severityInConfig, func(t *testing.T) {
			cfg := &Config{
				Presets: []string{"STANDARD"},
				Rules: map[string]RuleConfig{
					"NOISY_RULE": {"severity": tt.severityInConfig},
				},
				IgnoreOnly: map[string][]string{},
			}
			result, err := NewEngine(reg, cfg).Run([]string{filepath.Join(dir, "Foo.avsc")})
			if err != nil {
				t.Fatal(err)
			}

			if result.ErrorCount != tt.wantErrors {
				t.Errorf("ErrorCount = %d, want %d", result.ErrorCount, tt.wantErrors)
			}
			if result.WarningCount != tt.wantWarnings {
				t.Errorf("WarningCount = %d, want %d", result.WarningCount, tt.wantWarnings)
			}
			if result.InfoCount != tt.wantInfo {
				t.Errorf("InfoCount = %d, want %d", result.InfoCount, tt.wantInfo)
			}
		})
	}
}

func TestEngine_FilesWithErrorsCountsDistinctFiles(t *testing.T) {
	// FilesWithErrors counts files, not violations. A file with multiple
	// violations still counts as one file with errors.
	dir := t.TempDir()
	writeSchema(t, dir, "A.avsc")
	writeSchema(t, dir, "B.avsc")

	reg := NewRegistry()
	reg.Register(RuleMeta{Rule: &alwaysViolatesRule{"R1"}, Preset: PresetMinimal})
	reg.Register(RuleMeta{Rule: &alwaysViolatesRule{"R2"}, Preset: PresetMinimal})

	cfg := &Config{
		Presets:    []string{"MINIMAL"},
		Rules:      map[string]RuleConfig{},
		IgnoreOnly: map[string][]string{},
	}
	result, err := NewEngine(reg, cfg).Run([]string{
		filepath.Join(dir, "A.avsc"),
		filepath.Join(dir, "B.avsc"),
	})
	if err != nil {
		t.Fatal(err)
	}

	if result.ErrorCount != 4 {
		t.Errorf("2 rules × 2 files = 4 violations; ErrorCount = %d, want 4", result.ErrorCount)
	}
	if result.FilesWithErrors != 2 {
		t.Errorf("FilesWithErrors = %d, want 2", result.FilesWithErrors)
	}
}

func TestEngine_InvalidAvscFileCollectedAsParseError(t *testing.T) {
	// A file that is not valid JSON must be recorded in Result.ParseErrors so
	// that the rest of the files in the batch are still processed.
	dir := t.TempDir()
	bad := filepath.Join(dir, "broken.avsc")
	good := filepath.Join(dir, "Good.avsc")
	os.WriteFile(bad, []byte(`{not valid json`), 0644)
	writeSchema(t, dir, "Good.avsc")

	reg := NewRegistry()
	cfg := &Config{Presets: []string{"STANDARD"}, Rules: map[string]RuleConfig{}, IgnoreOnly: map[string][]string{}}

	result, err := NewEngine(reg, cfg).Run([]string{bad, good})
	if err != nil {
		t.Fatalf("Run must not return an error for per-file parse failures; got: %v", err)
	}
	if len(result.ParseErrors) != 1 {
		t.Errorf("ParseErrors = %d, want 1", len(result.ParseErrors))
	}
	if result.ParseErrors[0].File != bad {
		t.Errorf("ParseErrors[0].File = %q, want %q", result.ParseErrors[0].File, bad)
	}
	if result.FilesTotal != 2 {
		t.Errorf("FilesTotal = %d, want 2 (both files counted)", result.FilesTotal)
	}
	if result.FilesWithErrors != 1 {
		t.Errorf("FilesWithErrors = %d, want 1", result.FilesWithErrors)
	}
	_ = good
}

// writeSchema writes a minimal valid Avro record schema to dir/relPath,
// creating subdirectories as needed.
func writeSchema(t *testing.T, dir, relPath string) {
	t.Helper()
	full := filepath.Join(dir, relPath)
	if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
		t.Fatal(err)
	}
	schema := `{"type":"record","name":"Test","namespace":"test","fields":[]}`
	if err := os.WriteFile(full, []byte(schema), 0644); err != nil {
		t.Fatal(err)
	}
}
