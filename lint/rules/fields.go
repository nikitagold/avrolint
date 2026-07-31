package rules

import (
	"sort"
	"strings"

	"github.com/nikitagold/avrolint/lint"
)

// isNullType reports whether ft is the Avro "null" primitive.
func isNullType(ft lint.FieldType) bool {
	p, ok := ft.(*lint.PrimitiveType)
	return ok && p.Name == "null"
}

// unionContainsNull reports whether u has a null member (i.e. it is nullable).
func unionContainsNull(u *lint.UnionType) bool {
	for _, m := range u.Types {
		if isNullType(m) {
			return true
		}
	}
	return false
}

// RequireDefaultForNullableRule (FL-01) requires every nullable field (a union
// containing null) to declare a default. Without one, schema evolution and
// consumers that rely on defaults break. Note: Field.Default != nil means a
// default was given even if that default is JSON null — the parser distinguishes
// "default: null" from "no default" (see MVP_NOTES.md).
type RequireDefaultForNullableRule struct{}

func (r *RequireDefaultForNullableRule) ID() string { return "REQUIRE_DEFAULT_FOR_NULLABLE" }

func (r *RequireDefaultForNullableRule) Description() string {
	return "A nullable field (union containing null) must declare a default."
}

func (r *RequireDefaultForNullableRule) Check(schema *lint.Schema, _ lint.RuleConfig) []lint.Violation {
	var out []lint.Violation
	walkFields(schema.RootType, func(_ *lint.RecordType, field *lint.Field, path string) {
		u, ok := field.Type.(*lint.UnionType)
		if !ok || !unionContainsNull(u) {
			return
		}
		if field.Default != nil {
			return
		}
		out = append(out, lint.Violation{
			RuleID:  "FL-01",
			Path:    path,
			Message: "nullable field " + quote(field.Name) + " has no default",
		})
	})
	return out
}

// NullFirstInUnionRule (FL-02) requires null to be the first branch of any
// nullable union. Putting null first is the Avro convention that keeps default
// semantics unambiguous (the default must match the first branch's type).
type NullFirstInUnionRule struct{}

func (r *NullFirstInUnionRule) ID() string { return "NULL_FIRST_IN_UNION" }

func (r *NullFirstInUnionRule) Description() string {
	return "In a nullable union, null must be the first branch."
}

func (r *NullFirstInUnionRule) Check(schema *lint.Schema, _ lint.RuleConfig) []lint.Violation {
	var out []lint.Violation
	walkUnions(schema.RootType, func(u *lint.UnionType, path string) {
		if !unionContainsNull(u) {
			return
		}
		if len(u.Types) > 0 && isNullType(u.Types[0]) {
			return
		}
		out = append(out, lint.Violation{
			RuleID:  "FL-02",
			Path:    path,
			Message: "null must be the first branch of the union",
		})
	})
	return out
}

// NoFieldNamedTypeRule (FL-03) forbids a field named "type". While Avro permits
// it, "type" collides with the schema keyword in many tools and serializers and is
// a frequent source of confusion.
type NoFieldNamedTypeRule struct{}

func (r *NoFieldNamedTypeRule) ID() string { return "NO_FIELD_NAMED_TYPE" }

func (r *NoFieldNamedTypeRule) Description() string {
	return `A field must not be named "type".`
}

func (r *NoFieldNamedTypeRule) Check(schema *lint.Schema, _ lint.RuleConfig) []lint.Violation {
	var out []lint.Violation
	walkFields(schema.RootType, func(_ *lint.RecordType, field *lint.Field, path string) {
		if field.Name != "type" {
			return
		}
		out = append(out, lint.Violation{
			RuleID:  "FL-03",
			Path:    path,
			Message: `field must not be named "type"`,
		})
	})
	return out
}

// collectRecordRefs gathers the names of records referenced by ft, treating a
// nested record as an edge to that record rather than descending into its own
// fields (those belong to a separate graph node). Recursion in Avro can only occur
// through a named reference, so this captures every cycle-forming edge.
func collectRecordRefs(ft lint.FieldType, into map[string]bool) {
	switch t := ft.(type) {
	case *lint.RecordType:
		into[simpleName(t.Name)] = true
	case *lint.RefType:
		into[simpleName(t.Name)] = true
	case *lint.UnionType:
		for _, m := range t.Types {
			collectRecordRefs(m, into)
		}
	case *lint.ArrayType:
		collectRecordRefs(t.Items, into)
	case *lint.MapType:
		collectRecordRefs(t.Values, into)
	case *lint.LogicalType:
		collectRecordRefs(t.Base, into)
	}
}

// reaches reports whether target is reachable from start by following edges.
func reaches(edges map[string]map[string]bool, start, target string, visited map[string]bool) bool {
	for next := range edges[start] {
		if next == target {
			return true
		}
		if !visited[next] {
			visited[next] = true
			if reaches(edges, next, target, visited) {
				return true
			}
		}
	}
	return false
}

// NoRecursiveTypesRule (FL-04) forbids cyclic record references
// (record → ... → record). Recursive schemas cannot be represented in many
// downstream systems (flat columnar stores, SQL projections) and signal a modelling
// problem. Cycle detection runs over the reference graph of named records.
type NoRecursiveTypesRule struct{}

func (r *NoRecursiveTypesRule) ID() string { return "NO_RECURSIVE_TYPES" }

func (r *NoRecursiveTypesRule) Description() string {
	return "Records must not form a reference cycle."
}

func (r *NoRecursiveTypesRule) Check(schema *lint.Schema, _ lint.RuleConfig) []lint.Violation {
	edges := map[string]map[string]bool{}
	paths := map[string]string{}

	walkRecords(schema.RootType, func(rec *lint.RecordType, path string) {
		name := simpleName(rec.Name)
		if _, seen := paths[name]; !seen {
			paths[name] = rootPath(path)
		}
		if edges[name] == nil {
			edges[name] = map[string]bool{}
		}
		for _, f := range rec.Fields {
			collectRecordRefs(f.Type, edges[name])
		}
	})

	names := make([]string, 0, len(edges))
	for name := range edges {
		names = append(names, name)
	}
	sort.Strings(names)

	var out []lint.Violation
	for _, name := range names {
		if !reaches(edges, name, name, map[string]bool{}) {
			continue
		}
		out = append(out, lint.Violation{
			RuleID:  "FL-04",
			Path:    paths[name],
			Message: "record " + quote(name) + " is part of a recursive type cycle",
		})
	}
	return out
}

// hasBarePrimitive reports whether ft contains a bare primitive named any of want
// (a primitive not claimed by a logical type).
func hasBarePrimitive(ft lint.FieldType, want ...string) bool {
	found := false
	forEachBarePrimitive(ft, func(p *lint.PrimitiveType) {
		for _, w := range want {
			if p.Name == w {
				found = true
			}
		}
	})
	return found
}

// looksLikeDateField is a heuristic for field names that should carry a temporal
// logical type rather than a bare integer (createdAt, updated_at, eventDate, ...).
func looksLikeDateField(name string) bool {
	lower := strings.ToLower(name)
	switch {
	case strings.Contains(lower, "date"), strings.Contains(lower, "time"):
		return true
	case strings.HasSuffix(name, "At"), strings.HasSuffix(lower, "_at"):
		return true
	}
	return false
}

// looksLikeUUIDField is a heuristic for field names that should carry
// logicalType:uuid rather than a bare string (id is too broad, so we match only
// explicit uuid/guid).
func looksLikeUUIDField(name string) bool {
	lower := strings.ToLower(name)
	return strings.Contains(lower, "uuid") || strings.Contains(lower, "guid")
}

// NoBareBytesRule (FL-05) forbids the bare "bytes" type: bytes should always carry
// a logicalType (e.g. decimal) so its meaning is explicit.
type NoBareBytesRule struct{}

func (r *NoBareBytesRule) ID() string { return "NO_BARE_BYTES" }

func (r *NoBareBytesRule) Description() string {
	return "The bytes type must carry a logicalType, not be used bare."
}

func (r *NoBareBytesRule) Check(schema *lint.Schema, _ lint.RuleConfig) []lint.Violation {
	var out []lint.Violation
	walkFields(schema.RootType, func(_ *lint.RecordType, field *lint.Field, path string) {
		if !hasBarePrimitive(field.Type, "bytes") {
			return
		}
		out = append(out, lint.Violation{
			RuleID:  "FL-05",
			Path:    path,
			Message: "field " + quote(field.Name) + " uses bare bytes without a logicalType",
		})
	})
	return out
}

// NoBareIntForDatesRule (FL-06) flags date/time-looking fields typed as a bare int
// or long. Such fields should use a temporal logical type (date, timestamp-millis,
// ...) so consumers interpret the value correctly. This is a name-based heuristic.
type NoBareIntForDatesRule struct{}

func (r *NoBareIntForDatesRule) ID() string { return "NO_BARE_INT_FOR_DATES" }

func (r *NoBareIntForDatesRule) Description() string {
	return "Date/time fields must use a temporal logicalType, not a bare int/long."
}

func (r *NoBareIntForDatesRule) Check(schema *lint.Schema, _ lint.RuleConfig) []lint.Violation {
	var out []lint.Violation
	walkFields(schema.RootType, func(_ *lint.RecordType, field *lint.Field, path string) {
		if !looksLikeDateField(field.Name) || !hasBarePrimitive(field.Type, "int", "long") {
			return
		}
		out = append(out, lint.Violation{
			RuleID:  "FL-06",
			Path:    path,
			Message: "date/time field " + quote(field.Name) + " uses a bare int/long; use a temporal logicalType",
		})
	})
	return out
}

// FieldsHaveDefaultRule (FL-07) requires every field to declare a default (any
// value). Defaults make schema evolution safe: readers using a newer schema can
// fill missing fields. Stricter than REQUIRE_DEFAULT_FOR_NULLABLE, which only
// covers nullable fields.
type FieldsHaveDefaultRule struct{}

func (r *FieldsHaveDefaultRule) ID() string { return "FIELDS_HAVE_DEFAULT" }

func (r *FieldsHaveDefaultRule) Description() string {
	return "Every field must declare a default value."
}

func (r *FieldsHaveDefaultRule) Check(schema *lint.Schema, _ lint.RuleConfig) []lint.Violation {
	var out []lint.Violation
	walkFields(schema.RootType, func(_ *lint.RecordType, field *lint.Field, path string) {
		if field.Default != nil {
			return
		}
		out = append(out, lint.Violation{
			RuleID:  "FL-07",
			Path:    path,
			Message: "field " + quote(field.Name) + " has no default",
		})
	})
	return out
}
