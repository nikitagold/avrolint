package rules

import (
	"strings"

	"github.com/nikitagold/avrolint/lint"
)

// The CONFLUENT category covers conventions specific to the Confluent Schema
// Registry. Like COMPATIBILITY, some of its rules need context that does not exist
// in a single .avsc file:
//
//   - CF-03 NO_SCHEMA_REFERENCES_CYCLE — Confluent "references" form a graph across
//     registered subjects, supplied at registration time, not present in one schema
//     document. Within a single file the only cycles are named-type recursion, which
//     NO_RECURSIVE_TYPES (FL-04) already covers. CF-03 is therefore out of scope for
//     avrolint and belongs to a registry-aware tool.

// SubjectNamingStrategyRule (CF-01) checks that the schema can satisfy the
// configured Confluent subject naming strategy:
//
//   - "topic" (default): the subject is "<topic>-key"/"<topic>-value"; the topic is
//     external to the schema, so there is nothing to validate here (no-op).
//   - "record" / "topic_record": the subject embeds the fully-qualified record name,
//     so the root record must declare a namespace.
type SubjectNamingStrategyRule struct{}

func (r *SubjectNamingStrategyRule) ID() string { return "SUBJECT_NAMING_STRATEGY" }

func (r *SubjectNamingStrategyRule) Description() string {
	return "Schema must satisfy the configured Confluent subject naming strategy."
}

func (r *SubjectNamingStrategyRule) Check(schema *lint.Schema, cfg lint.RuleConfig) []lint.Violation {
	strategy := cfg.GetString("strategy", "topic")
	switch strategy {
	case "record", "topic_record":
		// requires a fully-qualified record name → namespace must be present
	default:
		// "topic" (and anything unknown): subject derives from an external topic name
		return nil
	}
	if schema.Root == nil || effectiveNamespace(schema.Root.Name, schema.Root.Namespace) != "" {
		return nil
	}
	return []lint.Violation{{
		RuleID:  "CF-01",
		Path:    rootPath(""),
		Message: "record must be fully-qualified (namespace required) for the " + quote(strategy) + " subject naming strategy",
	}}
}

// CompatibilityModeSetRule (CF-02) requires the schema to declare its compatibility
// mode explicitly via a top-level "compatibility" property (e.g.
// "compatibility": "BACKWARD"). Plain Avro does not define this — it is a team
// convention for keeping the intended registry compatibility mode next to the
// schema, rather than only in registry config. Checked against the raw JSON.
type CompatibilityModeSetRule struct{}

func (r *CompatibilityModeSetRule) ID() string { return "COMPATIBILITY_MODE_SET" }

func (r *CompatibilityModeSetRule) Description() string {
	return `Schema must declare a compatibility mode via a top-level "compatibility" property.`
}

func (r *CompatibilityModeSetRule) Check(schema *lint.Schema, _ lint.RuleConfig) []lint.Violation {
	if schema.Raw == nil {
		// non-object root (union/array/...) — no place for the property
		return nil
	}
	if v, ok := schema.Raw["compatibility"]; ok {
		if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
			return nil
		}
	}
	return []lint.Violation{{
		RuleID:  "CF-02",
		Path:    rootPath(""),
		Message: `schema does not declare a compatibility mode (top-level "compatibility" property)`,
	}}
}
