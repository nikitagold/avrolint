package rules

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/nikitagold/avrolint/lint"
)

// The COMMENTS category enforces documentation. It is a separate category (not part
// of any preset) because mandatory docs are often too noisy for legacy schema repos
// and should be opted into explicitly.

// docEmpty reports whether a doc string is missing or only whitespace.
func docEmpty(doc string) bool { return strings.TrimSpace(doc) == "" }

// docMentionsSymbol reports whether sym appears as a whole word in doc.
// It uses word-boundary logic so that "NEW" does not match "RENEWAL".
// Word characters are [A-Za-z0-9_].
func docMentionsSymbol(doc, sym string) bool {
	n := len(sym)
	for i := 0; i <= len(doc)-n; i++ {
		if doc[i:i+n] != sym {
			continue
		}
		before := i == 0 || !isWordByte(doc[i-1])
		after := i+n == len(doc) || !isWordByte(doc[i+n])
		if before && after {
			return true
		}
	}
	return false
}

func isWordByte(b byte) bool {
	return (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z') || (b >= '0' && b <= '9') || b == '_'
}

// CommentRecordRule (D-01) requires the root record to have a non-empty doc.
type CommentRecordRule struct{}

func (r *CommentRecordRule) ID() string { return "COMMENT_RECORD" }

func (r *CommentRecordRule) Description() string {
	return "The root record must have a non-empty doc."
}

func (r *CommentRecordRule) Check(schema *lint.Schema, _ lint.RuleConfig) []lint.Violation {
	if schema.Root == nil || !docEmpty(schema.Root.Doc) {
		return nil
	}
	return []lint.Violation{{
		RuleID:  "D-01",
		Path:    rootPath(""),
		Message: "root record " + quote(simpleName(schema.Root.Name)) + " has no doc",
	}}
}

// CommentFieldRule (D-02) requires every field to have a non-empty doc.
type CommentFieldRule struct{}

func (r *CommentFieldRule) ID() string { return "COMMENT_FIELD" }

func (r *CommentFieldRule) Description() string {
	return "Every field must have a non-empty doc."
}

func (r *CommentFieldRule) Check(schema *lint.Schema, _ lint.RuleConfig) []lint.Violation {
	var out []lint.Violation
	walkFields(schema.RootType, func(_ *lint.RecordType, field *lint.Field, path string) {
		if !docEmpty(field.Doc) {
			return
		}
		out = append(out, lint.Violation{
			RuleID:  "D-02",
			Path:    path,
			Message: "field " + quote(field.Name) + " has no doc",
		})
	})
	return out
}

// CommentEnumRule (D-03) requires every enum to have a non-empty doc.
type CommentEnumRule struct{}

func (r *CommentEnumRule) ID() string { return "COMMENT_ENUM" }

func (r *CommentEnumRule) Description() string {
	return "Every enum must have a non-empty doc."
}

func (r *CommentEnumRule) Check(schema *lint.Schema, _ lint.RuleConfig) []lint.Violation {
	var out []lint.Violation
	walkEnums(schema.RootType, func(en *lint.EnumType, path string) {
		if !docEmpty(en.Doc) {
			return
		}
		out = append(out, lint.Violation{
			RuleID:  "D-03",
			Path:    rootPath(path),
			Message: "enum " + quote(simpleName(en.Name)) + " has no doc",
		})
	})
	return out
}

// CommentEnumValueRule (D-04) requires each enum symbol to be documented in the
// enum's doc text. Avro has no per-symbol doc, so the convention is to describe the
// symbols in the enum-level doc; this rule checks each symbol is mentioned there.
// Enums with an empty doc are left to COMMENT_ENUM (D-03) so the two compose.
type CommentEnumValueRule struct{}

func (r *CommentEnumValueRule) ID() string { return "COMMENT_ENUM_VALUE" }

func (r *CommentEnumValueRule) Description() string {
	return "Each enum symbol must be documented in the enum's doc."
}

func (r *CommentEnumValueRule) Check(schema *lint.Schema, _ lint.RuleConfig) []lint.Violation {
	var out []lint.Violation
	walkEnums(schema.RootType, func(en *lint.EnumType, path string) {
		if docEmpty(en.Doc) { // D-03 owns the missing-doc case
			return
		}
		for _, sym := range en.Symbols {
			if docMentionsSymbol(en.Doc, sym) {
				continue
			}
			out = append(out, lint.Violation{
				RuleID:  "D-04",
				Path:    rootPath(path),
				Message: "enum symbol " + quote(sym) + " is not documented in the enum doc",
			})
		}
	})
	return out
}

// DocMinLengthRule (D-05) requires every present doc to be at least min_length
// characters (default 10), to discourage placeholder docs like "id". Empty docs are
// left to the COMMENT_* presence rules.
type DocMinLengthRule struct{}

func (r *DocMinLengthRule) ID() string { return "DOC_MIN_LENGTH" }

func (r *DocMinLengthRule) Description() string {
	return "Doc strings must meet a minimum length (default 10 characters)."
}

func (r *DocMinLengthRule) Check(schema *lint.Schema, cfg lint.RuleConfig) []lint.Violation {
	min := cfg.GetInt("min_length", 10)
	var out []lint.Violation

	check := func(kind, name, doc, path string) {
		trimmed := strings.TrimSpace(doc)
		if trimmed == "" || utf8.RuneCountInString(trimmed) >= min {
			return
		}
		out = append(out, lint.Violation{
			RuleID:  "D-05",
			Path:    rootPath(path),
			Message: kind + " " + quote(name) + " doc is shorter than " + strconv.Itoa(min) + " characters",
		})
	}

	walkRecords(schema.RootType, func(rec *lint.RecordType, path string) {
		check("record", simpleName(rec.Name), rec.Doc, path)
	})
	walkFields(schema.RootType, func(_ *lint.RecordType, field *lint.Field, path string) {
		check("field", field.Name, field.Doc, path)
	})
	walkEnums(schema.RootType, func(en *lint.EnumType, path string) {
		check("enum", simpleName(en.Name), en.Doc, path)
	})
	return out
}
