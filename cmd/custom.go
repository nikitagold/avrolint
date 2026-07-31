package cmd

import (
	"embed"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"text/template"

	"github.com/nikitagold/avrolint/lint"
)

// templatesFS holds the code-generation templates as real source files (editable,
// syntax-highlighted, kept out of the Go build by their .tmpl extension) compiled
// into the binary via go:embed — so a built avrolint is self-contained and does not
// read templates from disk at runtime.
//
//go:embed templates/gomod.tmpl templates/main.tmpl
var templatesFS embed.FS

const customUsage = `usage: avrolint custom [flags]

Build a custom avrolint binary with third-party rules compiled in.
Plugins are read from the plugins: section of avro.yaml.

Each plugin package must export:

    func Register(r *lint.Registry)

Example avro.yaml:

    lint:
      plugins:
        - module: github.com/acme/avro-rules
          version: v1.0.0

Flags:
`

// runCustomBuild implements the "avrolint custom" subcommand.
func runCustomBuild(args []string) error {
	fs := flag.NewFlagSet("avrolint custom", flag.ContinueOnError)
	fs.Usage = func() {
		fmt.Fprint(os.Stderr, customUsage)
		fs.PrintDefaults()
	}

	configPath := fs.String("config", "avro.yaml", "path to avro.yaml")
	output := fs.String("o", "./avrolint-custom", "output binary path")

	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return nil // -h/-help: usage already printed by fs.Usage
		}
		return err
	}

	cfg, err := lint.LoadConfig(*configPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	if len(cfg.Plugins) == 0 {
		return fmt.Errorf("no plugins defined in %s", *configPath)
	}

	outAbs, err := filepath.Abs(*output)
	if err != nil {
		return err
	}

	fmt.Fprintf(os.Stderr, "Building custom avrolint binary with %d plugin(s)...\n", len(cfg.Plugins))

	if err := buildCustomBinary(cfg.Plugins, outAbs); err != nil {
		return err
	}

	fmt.Fprintf(os.Stderr, "Built: %s\n", outAbs)
	return nil
}

// buildCustomBinary generates a temporary Go module, writes main.go that
// imports all plugins, and compiles it into a static binary at outPath.
func buildCustomBinary(plugins []lint.PluginConfig, outPath string) error {
	tmpDir, err := os.MkdirTemp("", "avrolint-custom-*")
	if err != nil {
		return fmt.Errorf("create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	modRef, replaceDir := avrolintModuleRef()

	if err := writeGoMod(tmpDir, modRef, replaceDir, plugins); err != nil {
		return err
	}
	if err := writeMain(tmpDir, plugins); err != nil {
		return err
	}

	goExe, err := exec.LookPath("go")
	if err != nil {
		return fmt.Errorf("go not found in PATH: %w", err)
	}

	if err := runCmd(goExe, tmpDir, "mod", "tidy"); err != nil {
		return fmt.Errorf("go mod tidy: %w", err)
	}
	if err := runCmd(goExe, tmpDir, "build", "-o", outPath, "."); err != nil {
		return fmt.Errorf("go build: %w", err)
	}

	return nil
}

// avrolintModuleRef returns the require line and (optionally) a replace directive
// for the github.com/nikitagold/avrolint module.
//
// When the binary was built from a local checkout (version == "(devel)"), we
// use a replace directive pointing to the current working directory so that
// the generated module can find the source without a published release.
func avrolintModuleRef() (require string, replaceDir string) {
	const modPath = "github.com/nikitagold/avrolint"

	info, ok := debug.ReadBuildInfo()
	if ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return modPath + " " + info.Main.Version, ""
	}

	// Development build: assume the user is running from the module root.
	cwd, _ := os.Getwd()
	return modPath + " v0.0.0", cwd
}

// goModTmpl is the go.mod template for the generated module (templates/gomod.tmpl).
var goModTmpl = template.Must(template.ParseFS(templatesFS, "templates/gomod.tmpl"))

func writeGoMod(dir, modRef, replaceDir string, plugins []lint.PluginConfig) error {
	f, err := os.Create(filepath.Join(dir, "go.mod"))
	if err != nil {
		return err
	}
	defer f.Close()

	return goModTmpl.Execute(f, map[string]any{
		"AvrolintRequire": modRef,
		"AvrolintModule":  "github.com/nikitagold/avrolint",
		"ReplaceDir":      replaceDir,
		"Plugins":         plugins,
	})
}

// mainTmpl is the main.go template for the generated binary (templates/main.tmpl).
var mainTmpl = template.Must(template.ParseFS(templatesFS, "templates/main.tmpl"))

func writeMain(dir string, plugins []lint.PluginConfig) error {
	f, err := os.Create(filepath.Join(dir, "main.go"))
	if err != nil {
		return err
	}
	defer f.Close()

	return mainTmpl.Execute(f, map[string]any{
		"Plugins": plugins,
	})
}

func runCmd(exe, dir string, args ...string) error {
	cmd := exec.Command(exe, args...)
	cmd.Dir = dir
	cmd.Stdout = os.Stderr // progress → stderr
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
