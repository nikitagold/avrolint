package rules

import "github.com/nikitagold/avrolint/lint"

// The COMPATIBILITY category catches evolution hazards before a schema is
// registered. Only single-schema-checkable rules live here.
//
// Two rules from the original plan are intentionally NOT implemented in avrolint:
//
//   - C-02 ALIASES_ON_RENAME           — detecting a rename requires the previous
//                                         schema version (a diff), not one file.
//   - C-03 NO_TYPE_CHANGE_WITHOUT_PROMOTION — "changed type" is meaningless without
//                                         the prior type to compare against.
//
// Both are genuine two-version concerns and already live in the sibling `avrodiff`
// tool (and its GitHub Action). Re-implementing them here from a single schema
// would only be a fake heuristic, so they are out of scope by design.

// NoFieldWithoutDefaultRule (C-01) requires every field to have a default, framed
// as forward compatibility: a reader using a newer schema can fill in fields that
// older data omits only if those fields have defaults. Mechanically this overlaps
// FIELDS_HAVE_DEFAULT (FL-07, STANDARD); it exists separately so the COMPATIBILITY
// category is self-contained when enabled without a preset.
type NoFieldWithoutDefaultRule struct{}

func (r *NoFieldWithoutDefaultRule) ID() string { return "NO_FIELD_WITHOUT_DEFAULT" }

func (r *NoFieldWithoutDefaultRule) Description() string {
	return "Every field must have a default to preserve forward compatibility."
}

func (r *NoFieldWithoutDefaultRule) Check(schema *lint.Schema, _ lint.RuleConfig) []lint.Violation {
	var out []lint.Violation
	walkFields(schema.RootType, func(_ *lint.RecordType, field *lint.Field, path string) {
		if field.Default != nil {
			return
		}
		out = append(out, lint.Violation{
			RuleID:  "C-01",
			Path:    path,
			Message: "field " + quote(field.Name) + " has no default, breaking forward compatibility",
		})
	})
	return out
}

// EnumDefaultBeforeAddRule (C-04) requires every enum to have a default so that
// symbols can be added later without breaking readers on the old schema (unknown
// symbols decode to the default). Mechanically overlaps ENUM_REQUIRE_DEFAULT (EN-01,
// MINIMAL); kept separate for the same self-contained-category reason as C-01.
type EnumDefaultBeforeAddRule struct{}

func (r *EnumDefaultBeforeAddRule) ID() string { return "ENUM_DEFAULT_BEFORE_ADD" }

func (r *EnumDefaultBeforeAddRule) Description() string {
	return "Every enum must have a default so symbols can be added compatibly."
}

func (r *EnumDefaultBeforeAddRule) Check(schema *lint.Schema, _ lint.RuleConfig) []lint.Violation {
	var out []lint.Violation
	walkEnums(schema.RootType, func(en *lint.EnumType, path string) {
		if en.Default != "" {
			return
		}
		out = append(out, lint.Violation{
			RuleID:  "C-04",
			Path:    rootPath(path),
			Message: "enum " + quote(simpleName(en.Name)) + " has no default; adding symbols later will break compatibility",
		})
	})
	return out
}
