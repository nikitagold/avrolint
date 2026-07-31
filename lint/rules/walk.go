package rules

import (
	"fmt"

	"github.com/nikitagold/avrolint/lint"
)

// This file holds the shared AST traversal used by most rules. Rules must not
// mutate the schema (read-only contract), and they must not assume the root is a
// record — the parser is total over Avro types (see MVP_NOTES.md). Every walker
// therefore starts from Schema.RootType and tolerates any root kind.
//
// The path strings accumulated here are human-oriented diagnostic locations
// (e.g. "fields[2].union[0].symbols"), not strict JSON Pointers. They exist to
// help a reader find the offending element, nothing more.

// childPath appends a segment to a parent path, omitting the leading separator
// at the root.
func childPath(parent, seg string) string {
	if parent == "" {
		return seg
	}
	return parent + "." + seg
}

// walkType visits every type node reachable from ft, depth-first, invoking visit
// with the node and its diagnostic path. The root is visited with path "".
func walkType(ft lint.FieldType, path string, visit func(lint.FieldType, string)) {
	if ft == nil {
		return
	}
	visit(ft, path)

	switch t := ft.(type) {
	case *lint.RecordType:
		for i, f := range t.Fields {
			walkType(f.Type, childPath(path, fmt.Sprintf("fields[%d]", i)), visit)
		}
	case *lint.UnionType:
		for i, m := range t.Types {
			walkType(m, childPath(path, fmt.Sprintf("union[%d]", i)), visit)
		}
	case *lint.ArrayType:
		walkType(t.Items, childPath(path, "items"), visit)
	case *lint.MapType:
		walkType(t.Values, childPath(path, "values"), visit)
	case *lint.LogicalType:
		// A logical type annotates its base in place — same location.
		walkType(t.Base, path, visit)
	}
}

// walkRecords visits every record reachable from root (root included if it is a
// record, plus all nested records).
func walkRecords(root lint.FieldType, fn func(rec *lint.RecordType, path string)) {
	walkType(root, "", func(ft lint.FieldType, path string) {
		if rec, ok := ft.(*lint.RecordType); ok {
			fn(rec, path)
		}
	})
}

// walkFields visits every field of every record, with the owning record and the
// field's diagnostic path.
func walkFields(root lint.FieldType, fn func(rec *lint.RecordType, field *lint.Field, path string)) {
	walkRecords(root, func(rec *lint.RecordType, path string) {
		for i, f := range rec.Fields {
			fn(rec, f, childPath(path, fmt.Sprintf("fields[%d]", i)))
		}
	})
}

// walkEnums visits every enum reachable from root.
func walkEnums(root lint.FieldType, fn func(en *lint.EnumType, path string)) {
	walkType(root, "", func(ft lint.FieldType, path string) {
		if en, ok := ft.(*lint.EnumType); ok {
			fn(en, path)
		}
	})
}

// walkUnions visits every union reachable from root.
func walkUnions(root lint.FieldType, fn func(u *lint.UnionType, path string)) {
	walkType(root, "", func(ft lint.FieldType, path string) {
		if u, ok := ft.(*lint.UnionType); ok {
			fn(u, path)
		}
	})
}

// walkLogicalTypes visits every logical type reachable from root.
func walkLogicalTypes(root lint.FieldType, fn func(l *lint.LogicalType, path string)) {
	walkType(root, "", func(ft lint.FieldType, path string) {
		if l, ok := ft.(*lint.LogicalType); ok {
			fn(l, path)
		}
	})
}

// forEachBarePrimitive visits every primitive in a field's own type subtree that is
// NOT the base of a logical type. Two leaf boundaries matter:
//
//   - LogicalType: its base primitive is "claimed" by the annotation (bytes under
//     logicalType:decimal is not bare), so we stop.
//   - RecordType: a nested record's fields are separate field nodes that walkFields
//     visits in their own right. Descending into them here would attribute their
//     primitives to the enclosing field — a double report and wrong location. So we
//     stop at record boundaries too.
//
// This is what the per-field NO_BARE_* rules need.
func forEachBarePrimitive(ft lint.FieldType, fn func(p *lint.PrimitiveType)) {
	switch t := ft.(type) {
	case *lint.PrimitiveType:
		fn(t)
	case *lint.UnionType:
		for _, m := range t.Types {
			forEachBarePrimitive(m, fn)
		}
	case *lint.ArrayType:
		forEachBarePrimitive(t.Items, fn)
	case *lint.MapType:
		forEachBarePrimitive(t.Values, fn)
	case *lint.RecordType:
		// boundary: a nested record's fields are visited separately
	case *lint.LogicalType:
		// boundary: the base is annotated, not bare
	}
}

// rootPath returns a path string suitable for reporting against the schema root,
// falling back to a readable placeholder when the path is empty.
func rootPath(path string) string {
	if path == "" {
		return "<root>"
	}
	return path
}
