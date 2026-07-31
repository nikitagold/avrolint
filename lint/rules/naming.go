package rules

import (
	"path/filepath"
	"strings"

	"github.com/nikitagold/avrolint/lint"
)

// Naming rules are parametric: the case convention is configurable per rule via
// the "style" parameter, because Avro naming conventions differ a lot between
// organisations. We do not ship hard-coded per-case rules (see MVP_NOTES.md).

// RecordNamingConventionRule (N-01) checks record names against a style
// (default PascalCase).
type RecordNamingConventionRule struct{}

func (r *RecordNamingConventionRule) ID() string { return "RECORD_NAMING_CONVENTION" }

func (r *RecordNamingConventionRule) Description() string {
	return "Record names must match the configured naming style (default PascalCase)."
}

func (r *RecordNamingConventionRule) Check(schema *lint.Schema, cfg lint.RuleConfig) []lint.Violation {
	style := resolveStyle(cfg, StylePascalCase)
	var out []lint.Violation
	walkRecords(schema.RootType, func(rec *lint.RecordType, path string) {
		name := simpleName(rec.Name)
		if matchesStyle(name, style) {
			return
		}
		out = append(out, lint.Violation{
			RuleID:  "N-01",
			Path:    rootPath(path),
			Message: "record " + quote(name) + " does not match style " + string(style),
		})
	})
	return out
}

// FieldNamingConventionRule (N-02) checks field names against a style
// (default camelCase).
type FieldNamingConventionRule struct{}

func (r *FieldNamingConventionRule) ID() string { return "FIELD_NAMING_CONVENTION" }

func (r *FieldNamingConventionRule) Description() string {
	return "Field names must match the configured naming style (default camelCase)."
}

func (r *FieldNamingConventionRule) Check(schema *lint.Schema, cfg lint.RuleConfig) []lint.Violation {
	style := resolveStyle(cfg, StyleCamelCase)
	var out []lint.Violation
	walkFields(schema.RootType, func(_ *lint.RecordType, field *lint.Field, path string) {
		if matchesStyle(field.Name, style) {
			return
		}
		out = append(out, lint.Violation{
			RuleID:  "N-02",
			Path:    path,
			Message: "field " + quote(field.Name) + " does not match style " + string(style),
		})
	})
	return out
}

// EnumNamingConventionRule (N-03) checks enum names against a style
// (default PascalCase).
type EnumNamingConventionRule struct{}

func (r *EnumNamingConventionRule) ID() string { return "ENUM_NAMING_CONVENTION" }

func (r *EnumNamingConventionRule) Description() string {
	return "Enum names must match the configured naming style (default PascalCase)."
}

func (r *EnumNamingConventionRule) Check(schema *lint.Schema, cfg lint.RuleConfig) []lint.Violation {
	style := resolveStyle(cfg, StylePascalCase)
	var out []lint.Violation
	walkEnums(schema.RootType, func(en *lint.EnumType, path string) {
		name := simpleName(en.Name)
		if matchesStyle(name, style) {
			return
		}
		out = append(out, lint.Violation{
			RuleID:  "N-03",
			Path:    rootPath(path),
			Message: "enum " + quote(name) + " does not match style " + string(style),
		})
	})
	return out
}

// EnumValueNamingConventionRule (N-04) checks enum symbols against a style
// (default UPPER_SNAKE_CASE).
type EnumValueNamingConventionRule struct{}

func (r *EnumValueNamingConventionRule) ID() string { return "ENUM_VALUE_NAMING_CONVENTION" }

func (r *EnumValueNamingConventionRule) Description() string {
	return "Enum symbols must match the configured naming style (default UPPER_SNAKE_CASE)."
}

func (r *EnumValueNamingConventionRule) Check(schema *lint.Schema, cfg lint.RuleConfig) []lint.Violation {
	style := resolveStyle(cfg, StyleUpperSnakeCase)
	var out []lint.Violation
	walkEnums(schema.RootType, func(en *lint.EnumType, path string) {
		for _, sym := range en.Symbols {
			if matchesStyle(sym, style) {
				continue
			}
			out = append(out, lint.Violation{
				RuleID:  "N-04",
				Path:    rootPath(path),
				Message: "enum symbol " + quote(sym) + " does not match style " + string(style),
			})
		}
	})
	return out
}

// NamespaceLowercaseRule (N-05) requires namespaces to contain no uppercase
// letters. (Reverse-domain shape is a separate STANDARD rule, N-06.)
type NamespaceLowercaseRule struct{}

func (r *NamespaceLowercaseRule) ID() string { return "NAMESPACE_LOWERCASE" }

func (r *NamespaceLowercaseRule) Description() string {
	return "Namespaces must be lowercase."
}

func (r *NamespaceLowercaseRule) Check(schema *lint.Schema, _ lint.RuleConfig) []lint.Violation {
	var out []lint.Violation
	report := func(name, namespace, path string) {
		ns := effectiveNamespace(name, namespace)
		if ns == "" || ns == strings.ToLower(ns) {
			return
		}
		out = append(out, lint.Violation{
			RuleID:  "N-05",
			Path:    rootPath(path),
			Message: "namespace " + quote(ns) + " must be lowercase",
		})
	}
	walkRecords(schema.RootType, func(rec *lint.RecordType, path string) {
		report(rec.Name, rec.Namespace, path)
	})
	walkEnums(schema.RootType, func(en *lint.EnumType, path string) {
		report(en.Name, en.Namespace, path)
	})
	return out
}

// NamespaceReverseDomainRule (N-06) requires namespaces to use reverse-domain
// notation (com.company.service): at least two dot-separated identifier segments.
type NamespaceReverseDomainRule struct{}

func (r *NamespaceReverseDomainRule) ID() string { return "NAMESPACE_REVERSE_DOMAIN" }

func (r *NamespaceReverseDomainRule) Description() string {
	return "Namespaces must use reverse-domain notation (com.company.service)."
}

func (r *NamespaceReverseDomainRule) Check(schema *lint.Schema, _ lint.RuleConfig) []lint.Violation {
	var out []lint.Violation
	report := func(name, namespace, path string) {
		ns := effectiveNamespace(name, namespace)
		if ns == "" || isReverseDomain(ns) {
			return
		}
		out = append(out, lint.Violation{
			RuleID:  "N-06",
			Path:    rootPath(path),
			Message: "namespace " + quote(ns) + " is not reverse-domain notation",
		})
	}
	walkRecords(schema.RootType, func(rec *lint.RecordType, path string) {
		report(rec.Name, rec.Namespace, path)
	})
	walkEnums(schema.RootType, func(en *lint.EnumType, path string) {
		report(en.Name, en.Namespace, path)
	})
	return out
}

// FileMatchRecordNameRule (N-07) requires the .avsc file name to match the root
// record's (simple) name, e.g. PaymentEvent.avsc -> record PaymentEvent.
type FileMatchRecordNameRule struct{}

func (r *FileMatchRecordNameRule) ID() string { return "FILE_MATCH_RECORD_NAME" }

func (r *FileMatchRecordNameRule) Description() string {
	return "The .avsc file name must match the root record name."
}

func (r *FileMatchRecordNameRule) Check(schema *lint.Schema, _ lint.RuleConfig) []lint.Violation {
	if schema.Root == nil || schema.FilePath == "" {
		return nil
	}
	base := filepath.Base(schema.FilePath)
	stem := strings.TrimSuffix(base, filepath.Ext(base))
	want := simpleName(schema.Root.Name)
	if stem == want {
		return nil
	}
	return []lint.Violation{{
		RuleID:  "N-07",
		Path:    rootPath(""),
		Message: "file " + quote(base) + " does not match root record name " + quote(want),
	}}
}
