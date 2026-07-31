# avrolint

A static quality and style linter for Avro schemas (`.avsc`).

```
$ avrolint ./schemas/

schemas/payments/PaymentEvent.avsc: [N-02] FIELD_NAMING_CONVENTION: field "user_id" does not match style camelCase
schemas/payments/PaymentEvent.avsc: [EN-01] ENUM_REQUIRE_DEFAULT: enum "Status" has no default

Found 2 error(s) in 1 file(s).
```

## Why

A schema that parses as valid JSON can still be a liability: no namespace, nullable
fields without defaults, enums that can't evolve, `bytes` with no `logicalType`,
undocumented records. These don't fail at parse time — they fail later, in
production or during schema evolution. `avrolint` catches them before the schema is
committed or registered.

`avrolint` analyses **a single schema at a time**. For evolution checks that compare
two versions (renames, type promotions, version bumps), use its sibling tool
[`avrodiff`](../avrodiff).

## Install

Build from source (requires the Go toolchain):

```bash
go build -o avrolint .
```

`go install github.com/nikitagold/avrolint@latest` also works and installs the binary
as `avrolint`.

## Usage

```bash
avrolint [flags] <path>...
```

Paths can be individual `.avsc` files or directories (walked recursively for
`.avsc` files).

| Flag | Default | Description |
|---|---|---|
| `--config` | — | Path to an `avro.yaml` config file |
| `--format` | `text` | Output format: `text` or `json` |
| `--preset` | — | Use only this preset or category (overrides config): `MINIMAL`, `BASIC`, `STANDARD`, `COMMENTS`, `COMPATIBILITY`, `CONFLUENT` |

**Exit codes:**

| Code | Meaning |
|---|---|
| `0` | No error-severity violations |
| `1` | Error-severity violations found, or a tool error (bad flags, file not found, invalid config) |

Violations with `warning` or `info` severity are reported but do not change the
exit code.

## Presets and categories

Rules are grouped along two independent axes.

**Presets** are a nested strictness ladder — each tier includes the previous:

| Preset | Includes | Adds |
|---|---|---|
| `MINIMAL` | — | Violations that cause runtime errors or broken compatibility |
| `BASIC` | `MINIMAL` | Naming and structure conventions |
| `STANDARD` | `BASIC` | Design and evolution best practices |

**Categories** are orthogonal topics, opt-in only (never pulled in by a preset):

| Category | Topic |
|---|---|
| `COMMENTS` | Mandatory documentation (`doc`) |
| `COMPATIBILITY` | Single-schema evolution hazards |
| `CONFLUENT` | Confluent Schema Registry conventions |

When no config and no `--preset` is given, `avrolint` runs the `STANDARD` preset.

See **[rules.md](rules.md)** for the full reference of all rules with examples.

## Configuration

`avrolint` reads `avro.yaml` from the working directory (or `--config <path>`). All
lint settings live under a `lint:` key.

```yaml
lint:
  # Which preset(s) / categorie(s) to run. Default: [STANDARD]
  presets: [STANDARD, COMMENTS]

  # Rule IDs (constants) to disable.
  except:
    - FIELDS_HAVE_DEFAULT

  # Per-rule parameters and severity.
  rules:
    FIELD_NAMING_CONVENTION:
      style: snake_case      # rule parameter
      severity: warning      # error (default) | warning | info
    DOC_MIN_LENGTH:
      min_length: 20

  # Skip these files entirely (glob or "dir/" prefix).
  ignore:
    - "legacy/"
    - "*.generated.avsc"

  # Skip a specific rule for matching files only.
  ignore_only:
    NO_FIELD_NAMED_TYPE:
      - "vendor/**"
```

**Severity** is configured per rule, not baked into the rule. `error` fails the run
(exit 1); `warning` and `info` are reported only.

Rule IDs used as config keys, in `except`, and in `ignore_only` are the **constant
names** (e.g. `FIELD_NAMING_CONVENTION`), not the short codes (`N-02`). The short
code is shown in output for quick reference.

## Custom rules (plugins)

Go has no runtime plugin loading that works reliably, so `avrolint` uses a
**"build your own binary"** model: third-party rules are compiled in.

A plugin package exports a single function:

```go
package myrules

import "github.com/nikitagold/avrolint/lint"

func Register(r *lint.Registry) {
    r.Register(lint.RuleMeta{Rule: &MyRule{}, Category: "CUSTOM"})
}
```

List plugins in `avro.yaml` (under `lint:`):

```yaml
lint:
  plugins:
    - module: github.com/acme/avro-rules
      version: v1.0.0
    - module: github.com/acme/more-rules
      import: github.com/acme/more-rules/plugin   # if Register isn't in the module root
      version: v0.5.0
```

Then build a custom binary with those rules compiled in:

```bash
avrolint custom                          # builds ./avrolint-custom
avrolint custom -o /usr/local/bin/avrolint-acme
```

`avrolint custom` generates a temporary Go module that imports each plugin and
compiles it together with the built-in rules. (Requires the `go` toolchain on
`PATH`.)

## CI integration

```yaml
# .github/workflows/lint-schemas.yml
- name: Lint Avro schemas
  run: avrolint --format json ./schemas/
```

`--format json` emits a stable machine-readable report:

```json
{
  "violations": [
    {
      "file": "schemas/PaymentEvent.avsc",
      "rule_id": "EN-01",
      "rule_name": "ENUM_REQUIRE_DEFAULT",
      "path": "fields[2]",
      "message": "enum \"Status\" has no default",
      "severity": "error"
    }
  ],
  "summary": {
    "files_total": 1,
    "files_with_errors": 1,
    "errors": 1,
    "warnings": 0,
    "info": 0
  }
}
```
