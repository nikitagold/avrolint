package rules

import "github.com/nikitagold/avrolint/lint"

// RequireNamespaceRule (S-01) requires the root record to declare a non-empty
// namespace. A schema without a namespace collides in the registry and scales
// poorly across teams. The namespace may be given explicitly or embedded as a
// dotted prefix of the record name — effectiveNamespace handles both.
type RequireNamespaceRule struct{}

func (r *RequireNamespaceRule) ID() string { return "REQUIRE_NAMESPACE" }

func (r *RequireNamespaceRule) Description() string {
	return "Root record must declare a non-empty namespace."
}

func (r *RequireNamespaceRule) Check(schema *lint.Schema, _ lint.RuleConfig) []lint.Violation {
	root := schema.Root
	if root == nil {
		// Non-record root — out of scope here; SINGLE_ROOT_RECORD owns that.
		return nil
	}
	if effectiveNamespace(root.Name, root.Namespace) != "" {
		return nil
	}
	return []lint.Violation{{
		RuleID:  "S-01",
		Path:    rootPath(""),
		Message: "root record " + quote(simpleName(root.Name)) + " has no namespace",
	}}
}

// SingleRootRecordRule (S-02) requires the schema root to be a single record.
// This is a policy, not a parse concern: the parser accepts any top-level Avro
// type (see MVP_NOTES.md), and this rule is where "root must be a record" lives.
type SingleRootRecordRule struct{}

func (r *SingleRootRecordRule) ID() string { return "SINGLE_ROOT_RECORD" }

func (r *SingleRootRecordRule) Description() string {
	return "The schema root must be a single record."
}

func (r *SingleRootRecordRule) Check(schema *lint.Schema, _ lint.RuleConfig) []lint.Violation {
	if _, ok := schema.RootType.(*lint.RecordType); ok {
		return nil
	}
	kind := "none"
	if schema.RootType != nil {
		kind = schema.RootType.TypeName()
	}
	return []lint.Violation{{
		RuleID:  "S-02",
		Path:    rootPath(""),
		Message: "schema root must be a single record, got " + kind,
	}}
}

// NoEmptyRecordRule (S-03) requires every record to declare at least one field.
type NoEmptyRecordRule struct{}

func (r *NoEmptyRecordRule) ID() string { return "NO_EMPTY_RECORD" }

func (r *NoEmptyRecordRule) Description() string {
	return "Every record must declare at least one field."
}

func (r *NoEmptyRecordRule) Check(schema *lint.Schema, _ lint.RuleConfig) []lint.Violation {
	var out []lint.Violation
	walkRecords(schema.RootType, func(rec *lint.RecordType, path string) {
		if len(rec.Fields) > 0 {
			return
		}
		out = append(out, lint.Violation{
			RuleID:  "S-03",
			Path:    rootPath(path),
			Message: "record " + quote(simpleName(rec.Name)) + " has no fields",
		})
	})
	return out
}

// NoInlineComplexTypesRule (S-04) requires nested records and enums to be defined
// as standalone named types and referenced by name, rather than defined inline
// within a field. In this AST an inline definition is a RecordType/EnumType node at
// a non-root location; a reference is a RefType. Extracting named types improves
// reuse and keeps schemas readable.
type NoInlineComplexTypesRule struct{}

func (r *NoInlineComplexTypesRule) ID() string { return "NO_INLINE_COMPLEX_TYPES" }

func (r *NoInlineComplexTypesRule) Description() string {
	return "Nested records and enums must be named types referenced by name, not defined inline."
}

func (r *NoInlineComplexTypesRule) Check(schema *lint.Schema, _ lint.RuleConfig) []lint.Violation {
	var out []lint.Violation
	walkRecords(schema.RootType, func(rec *lint.RecordType, path string) {
		if path == "" { // the root record is allowed
			return
		}
		out = append(out, lint.Violation{
			RuleID:  "S-04",
			Path:    path,
			Message: "record " + quote(simpleName(rec.Name)) + " is defined inline; extract it to a named type",
		})
	})
	walkEnums(schema.RootType, func(en *lint.EnumType, path string) {
		if path == "" { // a root-level enum is not "nested"
			return
		}
		out = append(out, lint.Violation{
			RuleID:  "S-04",
			Path:    path,
			Message: "enum " + quote(simpleName(en.Name)) + " is defined inline; extract it to a named type",
		})
	})
	return out
}

// rootField returns the root record's field with the given name, or nil.
func rootField(schema *lint.Schema, name string) *lint.Field {
	if schema.Root == nil {
		return nil
	}
	for _, f := range schema.Root.Fields {
		if f.Name == name {
			return f
		}
	}
	return nil
}

// RequireVersionRule (S-05) requires the root record to carry a string "version"
// field, so every event can be tagged with the schema version it was produced for.
type RequireVersionRule struct{}

func (r *RequireVersionRule) ID() string { return "REQUIRE_VERSION" }

func (r *RequireVersionRule) Description() string {
	return `Root record must have a string "version" field.`
}

func (r *RequireVersionRule) Check(schema *lint.Schema, _ lint.RuleConfig) []lint.Violation {
	if schema.Root == nil {
		return nil
	}
	f := rootField(schema, "version")
	if f != nil {
		if p, ok := f.Type.(*lint.PrimitiveType); ok && p.Name == "string" {
			return nil
		}
	}
	return []lint.Violation{{
		RuleID:  "S-05",
		Path:    rootPath(""),
		Message: `root record must have a string "version" field`,
	}}
}

// VersionSemverFormatRule (S-06) requires the "version" field's default value, when
// present as a string, to be a semantic version (1.0.0). The default is where the
// schema's own version literal lives; format is validated only when it exists so
// the rule composes cleanly with REQUIRE_VERSION.
type VersionSemverFormatRule struct{}

func (r *VersionSemverFormatRule) ID() string { return "VERSION_SEMVER_FORMAT" }

func (r *VersionSemverFormatRule) Description() string {
	return `The "version" field default must be a semantic version (e.g. 1.0.0).`
}

func (r *VersionSemverFormatRule) Check(schema *lint.Schema, _ lint.RuleConfig) []lint.Violation {
	f := rootField(schema, "version")
	if f == nil || f.Default == nil {
		return nil
	}
	s, ok := (*f.Default).(string)
	if !ok || isSemver(s) {
		return nil
	}
	return []lint.Violation{{
		RuleID:  "S-06",
		Path:    rootPath(""),
		Message: "version default " + quote(s) + " is not a semantic version",
	}}
}
