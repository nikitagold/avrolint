package lint

// Rule is the single interface to implement for a new lint rule.
// A rule does not know which preset or category it belongs to — that is the
// registry's concern.
type Rule interface {
	ID() string
	Description() string
	Check(schema *Schema, config RuleConfig) []Violation
}

// RuleMeta is the registration entry for a rule.
// Preset and Category are mutually exclusive: set one or the other.
type RuleMeta struct {
	Rule     Rule
	Preset   Preset // PresetMinimal | PresetBasic | PresetStandard
	Category string // "COMPATIBILITY" | "CONFLUENT" | "COMMENTS" | custom
}

// Preset represents the lint strictness tier.
type Preset int

const (
	PresetNone     Preset = iota
	PresetMinimal         // MINIMAL — violations cause runtime errors or broken compatibility
	PresetBasic           // BASIC = MINIMAL + naming/structure conventions
	PresetStandard        // STANDARD = BASIC + best practices
)

func (p Preset) String() string {
	switch p {
	case PresetMinimal:
		return "MINIMAL"
	case PresetBasic:
		return "BASIC"
	case PresetStandard:
		return "STANDARD"
	default:
		return ""
	}
}

// Violation is a single lint finding produced by a rule.
type Violation struct {
	RuleID   string
	RuleName string
	Path     string // diagnostic location of the element, e.g. "fields[2]" or "fields[2].union[0]" ("<root>" for the schema root)
	Message  string
	Severity Severity // set by the engine from config; rule should not set this
	File     string   // set by the engine
}

// Severity controls how a violation is reported and whether it affects exit code.
type Severity int

const (
	SeverityError   Severity = iota // exit code 1
	SeverityWarning                 // exit code 0
	SeverityInfo                    // informational only
)

func (s Severity) String() string {
	switch s {
	case SeverityWarning:
		return "warning"
	case SeverityInfo:
		return "info"
	default:
		return "error"
	}
}

// RuleConfig is the per-rule configuration block from avro.yaml.
// Rules call GetString / GetStrings / GetInt to read their parameters.
type RuleConfig map[string]any

func (c RuleConfig) Get(key string) (any, bool) {
	if c == nil {
		return nil, false
	}
	v, ok := c[key]
	return v, ok
}

func (c RuleConfig) GetString(key, defaultVal string) string {
	v, ok := c.Get(key)
	if !ok {
		return defaultVal
	}
	s, ok := v.(string)
	if !ok {
		return defaultVal
	}
	return s
}

func (c RuleConfig) GetStrings(key string, defaultVal []string) []string {
	v, ok := c.Get(key)
	if !ok {
		return defaultVal
	}
	switch val := v.(type) {
	case []string:
		return val
	case []any:
		result := make([]string, 0, len(val))
		for _, item := range val {
			if s, ok := item.(string); ok {
				result = append(result, s)
			}
		}
		return result
	}
	return defaultVal
}

func (c RuleConfig) GetInt(key string, defaultVal int) int {
	v, ok := c.Get(key)
	if !ok {
		return defaultVal
	}
	switch val := v.(type) {
	case int:
		return val
	case float64:
		return int(val)
	}
	return defaultVal
}
