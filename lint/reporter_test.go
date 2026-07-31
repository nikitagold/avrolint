package lint

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

// Tests for Reporter — the output formatting layer.
// These tests document the exact output contract so that changes to formatting
// are explicit and intentional.

// --- TextReporter --------------------------------------------------------

func TestTextReporter_PrintsOneLinePerViolation(t *testing.T) {
	result := &Result{
		FilesTotal: 1,
		Violations: []Violation{
			{File: "schemas/Foo.avsc", RuleID: "N-02", RuleName: "FIELD_NAMING_CONVENTION",
				Message: `field "user_id" does not match style camelCase`, Severity: SeverityError},
		},
		ErrorCount: 1,
	}

	var buf bytes.Buffer
	NewReporter("text").Print(&buf, result)
	out := buf.String()

	if !strings.Contains(out, "schemas/Foo.avsc") {
		t.Error("output must contain the file path")
	}
	if !strings.Contains(out, "[N-02]") {
		t.Error("output must contain the rule ID in brackets")
	}
	if !strings.Contains(out, "FIELD_NAMING_CONVENTION") {
		t.Error("output must contain the rule name")
	}
	if !strings.Contains(out, `field "user_id" does not match style camelCase`) {
		t.Error("output must contain the violation message")
	}
}

func TestTextReporter_WarningsAndInfoGetSeveritySuffix(t *testing.T) {
	// Error violations have no suffix (they are the default).
	// Warnings and info violations are annotated so users can distinguish them.
	result := &Result{
		FilesTotal: 1,
		Violations: []Violation{
			{File: "a.avsc", RuleID: "R1", RuleName: "RULE_ONE", Message: "msg", Severity: SeverityError},
			{File: "a.avsc", RuleID: "R2", RuleName: "RULE_TWO", Message: "msg", Severity: SeverityWarning},
			{File: "a.avsc", RuleID: "R3", RuleName: "RULE_THREE", Message: "msg", Severity: SeverityInfo},
		},
		ErrorCount:   1,
		WarningCount: 1,
		InfoCount:    1,
	}

	var buf bytes.Buffer
	NewReporter("text").Print(&buf, result)
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")

	// First three lines are violations, fourth is the blank line, fifth is summary.
	if strings.Contains(lines[0], "(error)") {
		t.Error("error violations must not have a severity suffix")
	}
	if !strings.Contains(lines[1], "(warning)") {
		t.Errorf("warning violation must have (warning) suffix; got: %s", lines[1])
	}
	if !strings.Contains(lines[2], "(info)") {
		t.Errorf("info violation must have (info) suffix; got: %s", lines[2])
	}
}

func TestTextReporter_SummaryWhenNoViolationsFound(t *testing.T) {
	result := &Result{FilesTotal: 3}

	var buf bytes.Buffer
	NewReporter("text").Print(&buf, result)
	out := buf.String()

	if !strings.Contains(out, "No issues found") {
		t.Errorf("clean run must report no issues; got: %q", out)
	}
	if !strings.Contains(out, "3 file") {
		t.Errorf("summary must mention the number of files checked; got: %q", out)
	}
}

func TestTextReporter_SummaryCountsErrorsWarningsAndInfo(t *testing.T) {
	result := &Result{
		FilesTotal:      2,
		FilesWithErrors: 1,
		ErrorCount:      2,
		WarningCount:    1,
		InfoCount:       3,
		Violations:      []Violation{{}, {}, {}, {}, {}, {}},
	}

	var buf bytes.Buffer
	NewReporter("text").Print(&buf, result)
	out := buf.String()

	if !strings.Contains(out, "2 error") {
		t.Errorf("summary must include error count; got: %q", out)
	}
	if !strings.Contains(out, "1 warning") {
		t.Errorf("summary must include warning count; got: %q", out)
	}
	if !strings.Contains(out, "3 info") {
		t.Errorf("summary must include info count; got: %q", out)
	}
}

// --- JSONReporter --------------------------------------------------------

func TestJSONReporter_OutputIsValidJSON(t *testing.T) {
	result := &Result{
		FilesTotal: 1,
		Violations: []Violation{
			{File: "Foo.avsc", RuleID: "N-01", RuleName: "RECORD_NAMING_CONVENTION",
				Message: "record does not match PascalCase", Severity: SeverityError},
		},
		ErrorCount: 1,
	}

	var buf bytes.Buffer
	NewReporter("json").Print(&buf, result)

	if !json.Valid(buf.Bytes()) {
		t.Fatalf("JSON reporter produced invalid JSON:\n%s", buf.String())
	}
}

func TestJSONReporter_ViolationContainsRequiredFields(t *testing.T) {
	result := &Result{
		FilesTotal: 1,
		Violations: []Violation{
			{
				File:     "schemas/Foo.avsc",
				RuleID:   "N-01",
				RuleName: "RECORD_NAMING_CONVENTION",
				Path:     "name",
				Message:  "record does not match PascalCase",
				Severity: SeverityWarning,
			},
		},
		WarningCount: 1,
	}

	var buf bytes.Buffer
	NewReporter("json").Print(&buf, result)

	var out struct {
		Violations []struct {
			File     string `json:"file"`
			RuleID   string `json:"rule_id"`
			RuleName string `json:"rule_name"`
			Path     string `json:"path"`
			Message  string `json:"message"`
			Severity string `json:"severity"`
		} `json:"violations"`
		Summary struct {
			FilesTotal      int `json:"files_total"`
			FilesWithErrors int `json:"files_with_errors"`
			Errors          int `json:"errors"`
			Warnings        int `json:"warnings"`
			Info            int `json:"info"`
		} `json:"summary"`
	}

	if err := json.Unmarshal(buf.Bytes(), &out); err != nil {
		t.Fatalf("failed to unmarshal JSON output: %v", err)
	}

	v := out.Violations[0]
	if v.File != "schemas/Foo.avsc" {
		t.Errorf("file: got %q, want %q", v.File, "schemas/Foo.avsc")
	}
	if v.RuleID != "N-01" {
		t.Errorf("rule_id: got %q, want %q", v.RuleID, "N-01")
	}
	if v.Severity != "warning" {
		t.Errorf("severity: got %q, want %q", v.Severity, "warning")
	}
	if out.Summary.Warnings != 1 {
		t.Errorf("summary.warnings: got %d, want 1", out.Summary.Warnings)
	}
}

func TestJSONReporter_EmptyViolationsIsArrayNotNull(t *testing.T) {
	// JSON consumers must be able to iterate violations without a nil check.
	// An absent violations array would break most JSON parsers and clients.
	result := &Result{FilesTotal: 1}

	var buf bytes.Buffer
	NewReporter("json").Print(&buf, result)

	var out map[string]json.RawMessage
	if err := json.Unmarshal(buf.Bytes(), &out); err != nil {
		t.Fatal(err)
	}

	raw := string(out["violations"])
	if raw == "null" {
		t.Error("violations must be an empty array [], not null")
	}
}

func TestNewReporter_UnknownFormatFallsBackToText(t *testing.T) {
	// An unrecognised format string must not panic or return nil.
	// It falls back to text so the output is always usable.
	r := NewReporter("xml")
	if _, ok := r.(*TextReporter); !ok {
		t.Errorf("unknown format must produce a TextReporter, got %T", r)
	}
}
