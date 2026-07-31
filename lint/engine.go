package lint

import (
	"path/filepath"
	"strings"
)

// ParseError records a file that could not be read or parsed as a valid Avro schema.
type ParseError struct {
	File    string
	Message string
}

// Engine runs rules against schema files using a Registry and Config.
type Engine struct {
	registry    *Registry
	config      *Config
	activeRules []RuleMeta // resolved once at construction
}

func NewEngine(registry *Registry, config *Config) *Engine {
	if config == nil {
		config = DefaultConfig()
	}
	return &Engine{
		registry:    registry,
		config:      config,
		activeRules: registry.Resolve(config),
	}
}

// Result holds the aggregated output of a lint run.
type Result struct {
	Violations      []Violation
	ParseErrors     []ParseError
	FilesTotal      int
	FilesWithErrors int
	ErrorCount      int
	WarningCount    int
	InfoCount       int
}

// Run lints all provided file paths and returns the aggregated result.
// Parse and I/O failures for individual files are collected in Result.ParseErrors
// so that all files are visited even when some cannot be parsed.
func (e *Engine) Run(files []string) (*Result, error) {
	result := &Result{}
	filesWithErrors := make(map[string]bool)

	for _, path := range files {
		if e.isFileIgnored(path) {
			continue
		}
		result.FilesTotal++

		violations, err := e.RunFile(path)
		if err != nil {
			result.ParseErrors = append(result.ParseErrors, ParseError{File: path, Message: err.Error()})
			filesWithErrors[path] = true
			continue
		}

		for _, v := range violations {
			result.Violations = append(result.Violations, v)
			switch v.Severity {
			case SeverityError:
				result.ErrorCount++
				filesWithErrors[path] = true
			case SeverityWarning:
				result.WarningCount++
				filesWithErrors[path] = true
			case SeverityInfo:
				result.InfoCount++
				filesWithErrors[path] = true
			}
		}
	}

	result.FilesWithErrors = len(filesWithErrors)
	return result, nil
}

// RunFile parses a single .avsc file and runs all active rules against it.
func (e *Engine) RunFile(path string) ([]Violation, error) {
	schema, err := ParseSchema(path)
	if err != nil {
		return nil, err
	}

	var violations []Violation

	for _, meta := range e.activeRules {
		ruleID := meta.Rule.ID()

		if e.isFileIgnoredForRule(path, ruleID) {
			continue
		}

		ruleCfg := e.config.Rules[ruleID]
		found := meta.Rule.Check(schema, ruleCfg)

		severity := severityFromConfig(ruleCfg)

		for _, v := range found {
			v.File = path
			v.Severity = severity
			if v.RuleName == "" {
				v.RuleName = ruleID
			}
			if v.RuleID == "" {
				v.RuleID = ruleID
			}
			violations = append(violations, v)
		}
	}

	return violations, nil
}

func (e *Engine) isFileIgnored(path string) bool {
	for _, pattern := range e.config.Ignore {
		if matchGlob(pattern, path) {
			return true
		}
	}
	return false
}

func (e *Engine) isFileIgnoredForRule(path, ruleID string) bool {
	patterns, ok := e.config.IgnoreOnly[ruleID]
	if !ok {
		return false
	}
	for _, pattern := range patterns {
		if matchGlob(pattern, path) {
			return true
		}
	}
	return false
}

// matchGlob supports directory prefix patterns ("legacy/", "generated/") and
// standard filepath glob patterns.
func matchGlob(pattern, path string) bool {
	// Directory prefix pattern: "legacy/" matches any path containing that segment.
	if strings.HasSuffix(pattern, "/") {
		dir := filepath.ToSlash(path)
		pat := strings.TrimSuffix(pattern, "/")
		for _, segment := range strings.Split(filepath.ToSlash(filepath.Dir(dir)), "/") {
			if segment == pat {
				return true
			}
		}
		if strings.HasPrefix(dir, pattern) {
			return true
		}
	}

	// Standard glob against the full path.
	if matched, err := filepath.Match(pattern, path); err == nil && matched {
		return true
	}

	// Standard glob against the base filename.
	if matched, err := filepath.Match(pattern, filepath.Base(path)); err == nil && matched {
		return true
	}

	return false
}

func severityFromConfig(cfg RuleConfig) Severity {
	switch strings.ToLower(cfg.GetString("severity", "error")) {
	case "warning":
		return SeverityWarning
	case "info":
		return SeverityInfo
	default:
		return SeverityError
	}
}
