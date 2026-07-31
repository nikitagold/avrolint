package lint

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// Reporter formats and writes lint results.
type Reporter interface {
	Print(w io.Writer, result *Result) error
}

// NewReporter returns a TextReporter or JSONReporter based on format.
// Accepted values: "text" (default), "json".
func NewReporter(format string) Reporter {
	if strings.EqualFold(format, "json") {
		return &JSONReporter{}
	}
	return &TextReporter{}
}

// TextReporter writes human-readable output, one violation per line.
type TextReporter struct{}

func (r *TextReporter) Print(w io.Writer, result *Result) error {
	for _, pe := range result.ParseErrors {
		if _, err := fmt.Fprintf(w, "%s: [parse error] %s\n", pe.File, pe.Message); err != nil {
			return err
		}
	}
	for _, v := range result.Violations {
		line := fmt.Sprintf("%s: [%s] %s: %s", v.File, v.RuleID, v.RuleName, v.Message)
		if v.Severity != SeverityError {
			line += fmt.Sprintf(" (%s)", v.Severity)
		}
		if _, err := fmt.Fprintln(w, line); err != nil {
			return err
		}
	}

	if len(result.ParseErrors) > 0 || len(result.Violations) > 0 {
		if _, err := fmt.Fprintln(w); err != nil {
			return err
		}
	}

	_, err := fmt.Fprintln(w, textSummary(result))
	return err
}

func textSummary(r *Result) string {
	if r.ErrorCount == 0 && r.WarningCount == 0 && r.InfoCount == 0 && len(r.ParseErrors) == 0 {
		return fmt.Sprintf("No issues found in %d file(s).", r.FilesTotal)
	}

	var parts []string
	if len(r.ParseErrors) > 0 {
		parts = append(parts, fmt.Sprintf("%d parse error(s)", len(r.ParseErrors)))
	}
	if r.ErrorCount > 0 {
		parts = append(parts, fmt.Sprintf("%d error(s)", r.ErrorCount))
	}
	if r.WarningCount > 0 {
		parts = append(parts, fmt.Sprintf("%d warning(s)", r.WarningCount))
	}
	if r.InfoCount > 0 {
		parts = append(parts, fmt.Sprintf("%d info(s)", r.InfoCount))
	}

	return fmt.Sprintf("Found %s in %d file(s).", strings.Join(parts, ", "), r.FilesWithErrors)
}

// JSONReporter writes machine-readable JSON.
type JSONReporter struct{}

func (r *JSONReporter) Print(w io.Writer, result *Result) error {
	type jsonViolation struct {
		File     string `json:"file"`
		RuleID   string `json:"rule_id"`
		RuleName string `json:"rule_name"`
		Path     string `json:"path,omitempty"`
		Message  string `json:"message"`
		Severity string `json:"severity"`
	}
	type jsonParseError struct {
		File    string `json:"file"`
		Message string `json:"message"`
	}
	type jsonSummary struct {
		FilesTotal      int `json:"files_total"`
		FilesWithErrors int `json:"files_with_errors"`
		Errors          int `json:"errors"`
		Warnings        int `json:"warnings"`
		Info            int `json:"info"`
	}
	type jsonOutput struct {
		Violations  []jsonViolation  `json:"violations"`
		ParseErrors []jsonParseError `json:"parse_errors"`
		Summary     jsonSummary      `json:"summary"`
	}

	out := jsonOutput{
		Violations:  make([]jsonViolation, 0, len(result.Violations)),
		ParseErrors: make([]jsonParseError, 0, len(result.ParseErrors)),
		Summary: jsonSummary{
			FilesTotal:      result.FilesTotal,
			FilesWithErrors: result.FilesWithErrors,
			Errors:          result.ErrorCount,
			Warnings:        result.WarningCount,
			Info:            result.InfoCount,
		},
	}

	for _, v := range result.Violations {
		out.Violations = append(out.Violations, jsonViolation{
			File:     v.File,
			RuleID:   v.RuleID,
			RuleName: v.RuleName,
			Path:     v.Path,
			Message:  v.Message,
			Severity: v.Severity.String(),
		})
	}
	for _, pe := range result.ParseErrors {
		out.ParseErrors = append(out.ParseErrors, jsonParseError{
			File:    pe.File,
			Message: pe.Message,
		})
	}

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}
