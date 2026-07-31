package lint

// This file contains shared test helpers used across all lint package tests.
// They are not exported and exist only to reduce boilerplate in test files.

// stubRule is a no-op Rule for use in registry and engine tests.
// Production rules implement real checks; here we only care about
// how rules are registered and resolved — not what they find.
type stubRule struct{ id string }

func (r *stubRule) ID() string                                { return r.id }
func (r *stubRule) Description() string                       { return r.id }
func (r *stubRule) Check(_ *Schema, _ RuleConfig) []Violation { return nil }

// alwaysViolatesRule returns exactly one violation on every schema.
// Used to test engine behaviour (ignore, severity) without real rules.
type alwaysViolatesRule struct{ id string }

func (r *alwaysViolatesRule) ID() string          { return r.id }
func (r *alwaysViolatesRule) Description() string { return r.id }
func (r *alwaysViolatesRule) Check(_ *Schema, _ RuleConfig) []Violation {
	return []Violation{{RuleID: r.id, Message: "always fails"}}
}

// ruleIDs extracts Rule IDs from a slice of RuleMeta for easier assertions.
func ruleIDs(metas []RuleMeta) []string {
	ids := make([]string, len(metas))
	for i, m := range metas {
		ids[i] = m.Rule.ID()
	}
	return ids
}

// containsID reports whether id appears in ids.
func containsID(ids []string, id string) bool {
	for _, v := range ids {
		if v == id {
			return true
		}
	}
	return false
}
