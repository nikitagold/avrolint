package rules

import (
	"strings"

	"github.com/nikitagold/avrolint/lint"
)

// EnumRequireDefaultRule (EN-01) requires every enum to declare a default symbol.
// Without a default, adding or removing symbols breaks consumers that encounter an
// unknown value — the default is what makes enums forward-compatible.
type EnumRequireDefaultRule struct{}

func (r *EnumRequireDefaultRule) ID() string { return "ENUM_REQUIRE_DEFAULT" }

func (r *EnumRequireDefaultRule) Description() string {
	return "Every enum must declare a default symbol."
}

func (r *EnumRequireDefaultRule) Check(schema *lint.Schema, _ lint.RuleConfig) []lint.Violation {
	var out []lint.Violation
	walkEnums(schema.RootType, func(en *lint.EnumType, path string) {
		if en.Default == "" {
			out = append(out, lint.Violation{
				RuleID:  "EN-01",
				Path:    rootPath(path),
				Message: "enum " + quote(simpleName(en.Name)) + " has no default",
			})
			return
		}
		for _, sym := range en.Symbols {
			if en.Default == sym {
				return
			}
		}
		out = append(out, lint.Violation{
			RuleID:  "EN-01",
			Path:    rootPath(path),
			Message: "enum " + quote(simpleName(en.Name)) + " default " + quote(en.Default) + " is not one of its symbols",
		})
	})
	return out
}

// EnumDefaultIsUnknownRule (EN-02) requires an enum's default to be a catch-all
// sentinel (UNKNOWN / UNSPECIFIED by default; configurable via allowed_values), so
// unrecognised values from newer producers decode to an explicit "unknown".
type EnumDefaultIsUnknownRule struct{}

func (r *EnumDefaultIsUnknownRule) ID() string { return "ENUM_DEFAULT_IS_UNKNOWN" }

func (r *EnumDefaultIsUnknownRule) Description() string {
	return "An enum default should be a catch-all sentinel (e.g. UNKNOWN, UNSPECIFIED)."
}

func (r *EnumDefaultIsUnknownRule) Check(schema *lint.Schema, cfg lint.RuleConfig) []lint.Violation {
	allowed := cfg.GetStrings("allowed_values", []string{"UNKNOWN", "UNSPECIFIED"})
	var out []lint.Violation
	walkEnums(schema.RootType, func(en *lint.EnumType, path string) {
		if en.Default == "" { // ENUM_REQUIRE_DEFAULT owns the missing-default case
			return
		}
		for _, a := range allowed {
			if en.Default == a {
				return
			}
		}
		out = append(out, lint.Violation{
			RuleID:  "EN-02",
			Path:    rootPath(path),
			Message: "enum default " + quote(en.Default) + " is not one of " + strings.Join(allowed, ", "),
		})
	})
	return out
}

// EnumValuePrefixRule (EN-03) requires enum symbols to be prefixed with the enum's
// name in UPPER_SNAKE_CASE (OrderStatus -> ORDER_STATUS_NEW). This disambiguates
// symbols that would otherwise collide across enums in generated code.
//
// Note: this can conflict with ENUM_DEFAULT_IS_UNKNOWN (a bare "UNKNOWN" default
// lacks the prefix). Both are STANDARD and independently configurable — enabling
// both means symbols like ORDER_STATUS_UNKNOWN.
type EnumValuePrefixRule struct{}

func (r *EnumValuePrefixRule) ID() string { return "ENUM_VALUE_PREFIX" }

func (r *EnumValuePrefixRule) Description() string {
	return "Enum symbols must be prefixed with the enum name in UPPER_SNAKE_CASE."
}

func (r *EnumValuePrefixRule) Check(schema *lint.Schema, _ lint.RuleConfig) []lint.Violation {
	var out []lint.Violation
	walkEnums(schema.RootType, func(en *lint.EnumType, path string) {
		prefix := pascalToUpperSnake(simpleName(en.Name)) + "_"
		for _, sym := range en.Symbols {
			if strings.HasPrefix(sym, prefix) {
				continue
			}
			out = append(out, lint.Violation{
				RuleID:  "EN-03",
				Path:    rootPath(path),
				Message: "enum symbol " + quote(sym) + " is missing prefix " + quote(prefix),
			})
		}
	})
	return out
}

// NoSingleValueEnumRule (EN-04) flags an enum with a single symbol: a one-value
// enum carries no information and usually signals a modelling mistake.
type NoSingleValueEnumRule struct{}

func (r *NoSingleValueEnumRule) ID() string { return "NO_SINGLE_VALUE_ENUM" }

func (r *NoSingleValueEnumRule) Description() string {
	return "An enum must have more than one symbol."
}

func (r *NoSingleValueEnumRule) Check(schema *lint.Schema, _ lint.RuleConfig) []lint.Violation {
	var out []lint.Violation
	walkEnums(schema.RootType, func(en *lint.EnumType, path string) {
		if len(en.Symbols) != 1 {
			return
		}
		out = append(out, lint.Violation{
			RuleID:  "EN-04",
			Path:    rootPath(path),
			Message: "enum " + quote(simpleName(en.Name)) + " has a single symbol",
		})
	})
	return out
}
