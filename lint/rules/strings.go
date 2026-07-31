package rules

import (
	"regexp"
	"strings"

	"github.com/nikitagold/avrolint/lint"
)

// NamingStyle is a case convention checked by the N-0x naming rules.
type NamingStyle string

const (
	StylePascalCase     NamingStyle = "PascalCase"       // MyRecord
	StyleCamelCase      NamingStyle = "camelCase"        // myField
	StyleSnakeCase      NamingStyle = "snake_case"       // my_field
	StyleUpperSnakeCase NamingStyle = "UPPER_SNAKE_CASE" // MY_FIELD
)

var stylePatterns = map[NamingStyle]*regexp.Regexp{
	StylePascalCase:     regexp.MustCompile(`^[A-Z][a-zA-Z0-9]*$`),
	StyleCamelCase:      regexp.MustCompile(`^[a-z][a-zA-Z0-9]*$`),
	StyleSnakeCase:      regexp.MustCompile(`^[a-z][a-z0-9]*(_[a-z0-9]+)*$`),
	StyleUpperSnakeCase: regexp.MustCompile(`^[A-Z][A-Z0-9]*(_[A-Z0-9]+)*$`),
}

// matchesStyle reports whether name conforms to the given naming style.
// An unknown style or an empty name never matches.
func matchesStyle(name string, style NamingStyle) bool {
	re, ok := stylePatterns[style]
	if !ok || name == "" {
		return false
	}
	return re.MatchString(name)
}

// resolveStyle reads the "style" parameter from a rule's config, falling back to
// def when the value is absent or names an unknown style (so a typo in the config
// never silently flags every name).
func resolveStyle(cfg lint.RuleConfig, def NamingStyle) NamingStyle {
	s := NamingStyle(cfg.GetString("style", string(def)))
	if _, ok := stylePatterns[s]; !ok {
		return def
	}
	return s
}

// effectiveNamespace resolves the namespace of a named Avro type. Avro permits the
// namespace to be embedded as a dotted prefix of the name ("com.foo.Bar"); when the
// name is dotted, that prefix wins over the explicit namespace field. This is the
// single place that logic lives so the rules don't each re-derive it (see
// MVP_NOTES.md "Namespace решаем в правилах, но через один хелпер").
func effectiveNamespace(name, namespace string) string {
	if i := strings.LastIndex(name, "."); i >= 0 {
		return name[:i]
	}
	return namespace
}

// simpleName returns the unqualified name, stripping any dotted namespace prefix.
func simpleName(name string) string {
	if i := strings.LastIndex(name, "."); i >= 0 {
		return name[i+1:]
	}
	return name
}

// quote wraps s in double quotes for use in violation messages.
func quote(s string) string { return `"` + s + `"` }

// pascalToUpperSnake converts a PascalCase/camelCase name to UPPER_SNAKE_CASE,
// inserting an underscore before each interior uppercase letter:
// "OrderStatus" -> "ORDER_STATUS". Used to derive an enum's symbol prefix (EN-03).
func pascalToUpperSnake(name string) string {
	var b strings.Builder
	for i, r := range name {
		if i > 0 && r >= 'A' && r <= 'Z' {
			b.WriteByte('_')
		}
		b.WriteRune(r)
	}
	return strings.ToUpper(b.String())
}

// reverseDomainSegment matches one segment of a reverse-domain namespace.
var reverseDomainSegment = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_]*$`)

// isReverseDomain reports whether ns looks like reverse-domain notation
// ("com.company.service"): at least two dot-separated identifier segments.
func isReverseDomain(ns string) bool {
	parts := strings.Split(ns, ".")
	if len(parts) < 2 {
		return false
	}
	for _, p := range parts {
		if !reverseDomainSegment.MatchString(p) {
			return false
		}
	}
	return true
}

// semverPattern matches a semantic version like 1.0.0 (with optional pre-release
// and build metadata).
var semverPattern = regexp.MustCompile(`^\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?(\+[0-9A-Za-z.-]+)?$`)

// isSemver reports whether s is a semantic version string.
func isSemver(s string) bool { return semverPattern.MatchString(s) }
