package cmd

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/nikitagold/avrolint/lint"
	"github.com/nikitagold/avrolint/lint/rules"
)

// ErrViolationsFound is returned by Execute when error-severity violations or
// parse errors are found. The violation report has already been printed; the
// caller should exit with status 1 without printing an additional message.
var ErrViolationsFound = errors.New("violations found")

const usage = `usage: avrolint [flags] <path>...

Lint Avro schema files (.avsc). Paths can be files or directories (walked recursively).

Flags:
`

// Execute runs the CLI. It dispatches to subcommands (e.g. "custom") or runs
// the linter directly.
func Execute() error {
	return ExecuteWithPlugins(nil)
}

// ExecuteWithPlugins is the entry point for custom binaries that compile in
// third-party rules. extraPlugins is called after built-in rules are registered.
func ExecuteWithPlugins(extraPlugins []func(*lint.Registry)) error {
	if len(os.Args) > 1 && os.Args[1] == "custom" {
		return runCustomBuild(os.Args[2:])
	}

	fs := flag.NewFlagSet("avrolint", flag.ContinueOnError)
	fs.Usage = func() {
		fmt.Fprint(os.Stderr, usage)
		fs.PrintDefaults()
	}

	configPath := fs.String("config", "", "path to avro.yaml config file")
	format := fs.String("format", "text", "output format: text or json")
	preset := fs.String("preset", "", "use only this preset or category: MINIMAL, BASIC, STANDARD, COMMENTS, COMPATIBILITY, CONFLUENT")

	if err := fs.Parse(os.Args[1:]); err != nil {
		if err == flag.ErrHelp {
			return nil // -h/-help: usage already printed by fs.Usage
		}
		return err
	}

	paths := fs.Args()
	if len(paths) == 0 {
		fs.Usage()
		return fmt.Errorf("at least one path is required")
	}

	if *format != "text" && *format != "json" {
		return fmt.Errorf("unknown format %q: must be text or json", *format)
	}

	cfg, err := loadConfig(*configPath, *preset)
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}

	files, err := collectFiles(paths)
	if err != nil {
		return fmt.Errorf("collect files: %w", err)
	}

	registry := lint.NewRegistry()
	rules.RegisterAll(registry)
	for _, plug := range extraPlugins {
		plug(registry)
	}

	for _, tok := range registry.UnknownTokens(cfg) {
		fmt.Fprintf(os.Stderr, "warning: unknown preset or category %q — no rules will be activated for this token\n", tok)
	}

	engine := lint.NewEngine(registry, cfg)

	result, err := engine.Run(files)
	if err != nil {
		// Parse / IO error: return it to the caller (main), which exits 1.
		return err
	}

	reporter := lint.NewReporter(*format)
	if err := reporter.Print(os.Stdout, result); err != nil {
		return fmt.Errorf("write output: %w", err)
	}

	// Error-severity violations and parse errors fail the run; warnings and info do not.
	if result.ErrorCount > 0 || len(result.ParseErrors) > 0 {
		return ErrViolationsFound
	}
	return nil
}

// loadConfig resolves the active config by precedence: an explicit --preset flag
// wins; else an explicit --config file; else ./avro.yaml if present; else the
// built-in default (preset STANDARD).
func loadConfig(configPath, preset string) (*lint.Config, error) {
	if preset != "" {
		return &lint.Config{
			Presets:    []string{preset},
			Rules:      make(map[string]lint.RuleConfig),
			IgnoreOnly: make(map[string][]string),
		}, nil
	}

	if configPath != "" {
		return lint.LoadConfig(configPath)
	}

	if _, err := os.Stat("avro.yaml"); err == nil {
		return lint.LoadConfig("avro.yaml")
	}

	fmt.Fprintln(os.Stderr, "warning: no avro.yaml found, using default preset STANDARD")
	return lint.DefaultConfig(), nil
}

// collectFiles expands the given paths into a list of .avsc files: files are taken
// as-is, directories are walked recursively for .avsc files.
func collectFiles(paths []string) ([]string, error) {
	var files []string
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil {
			return nil, fmt.Errorf("stat %s: %w", path, err)
		}
		if !info.IsDir() {
			if filepath.Ext(path) != ".avsc" {
				return nil, fmt.Errorf("%s is not an Avro schema file (.avsc)", path)
			}
			files = append(files, path)
			continue
		}
		err = filepath.WalkDir(path, func(p string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() && filepath.Ext(p) == ".avsc" {
				files = append(files, p)
			}
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("walk %s: %w", path, err)
		}
	}
	return files, nil
}
