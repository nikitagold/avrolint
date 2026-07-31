package rules

import (
	"testing"

	"github.com/nikitagold/avrolint/lint"
)

func TestRegisterAll_MinimalRules(t *testing.T) {
	r := lint.NewRegistry()
	RegisterAll(r)

	want := map[string]bool{
		"REQUIRE_NAMESPACE":            false,
		"REQUIRE_DEFAULT_FOR_NULLABLE": false,
		"NULL_FIRST_IN_UNION":          false,
		"ENUM_REQUIRE_DEFAULT":         false,
		"DECIMAL_REQUIRE_PRECISION":    false,
		"DECIMAL_REQUIRE_SCALE":        false,
	}

	for _, meta := range r.All() {
		id := meta.Rule.ID()
		if _, ok := want[id]; ok {
			want[id] = true
			if meta.Preset != lint.PresetMinimal {
				t.Errorf("rule %s: preset = %v, want MINIMAL", id, meta.Preset)
			}
		}
		if meta.Rule.Description() == "" {
			t.Errorf("rule %s: empty Description()", id)
		}
	}

	for id, seen := range want {
		if !seen {
			t.Errorf("rule %s not registered", id)
		}
	}
}

func TestRegisterAll_BasicRules(t *testing.T) {
	r := lint.NewRegistry()
	RegisterAll(r)

	want := map[string]bool{
		"RECORD_NAMING_CONVENTION":     false,
		"FIELD_NAMING_CONVENTION":      false,
		"ENUM_NAMING_CONVENTION":       false,
		"ENUM_VALUE_NAMING_CONVENTION": false,
		"NAMESPACE_LOWERCASE":          false,
		"SINGLE_ROOT_RECORD":           false,
		"NO_EMPTY_RECORD":              false,
		"NO_FIELD_NAMED_TYPE":          false,
		"NO_RECURSIVE_TYPES":           false,
	}

	for _, meta := range r.All() {
		id := meta.Rule.ID()
		if _, ok := want[id]; ok {
			want[id] = true
			if meta.Preset != lint.PresetBasic {
				t.Errorf("rule %s: preset = %v, want BASIC", id, meta.Preset)
			}
		}
	}

	for id, seen := range want {
		if !seen {
			t.Errorf("rule %s not registered", id)
		}
	}
}

func TestRegisterAll_StandardRules(t *testing.T) {
	r := lint.NewRegistry()
	RegisterAll(r)

	want := map[string]bool{
		"NAMESPACE_REVERSE_DOMAIN":     false,
		"FILE_MATCH_RECORD_NAME":       false,
		"NO_INLINE_COMPLEX_TYPES":      false,
		"REQUIRE_VERSION":              false,
		"VERSION_SEMVER_FORMAT":        false,
		"NO_BARE_BYTES":                false,
		"NO_BARE_INT_FOR_DATES":        false,
		"FIELDS_HAVE_DEFAULT":          false,
		"ENUM_DEFAULT_IS_UNKNOWN":      false,
		"ENUM_VALUE_PREFIX":            false,
		"NO_SINGLE_VALUE_ENUM":         false,
		"TIMESTAMP_PRECISION":          false,
		"UUID_USE_STRING_LOGICAL_TYPE": false,
	}

	for _, meta := range r.All() {
		id := meta.Rule.ID()
		if _, ok := want[id]; ok {
			want[id] = true
			if meta.Preset != lint.PresetStandard {
				t.Errorf("rule %s: preset = %v, want STANDARD", id, meta.Preset)
			}
		}
	}

	for id, seen := range want {
		if !seen {
			t.Errorf("rule %s not registered", id)
		}
	}
}

func TestRegisterAll_CommentsCategory(t *testing.T) {
	r := lint.NewRegistry()
	RegisterAll(r)

	want := map[string]bool{
		"COMMENT_RECORD":     false,
		"COMMENT_FIELD":      false,
		"COMMENT_ENUM":       false,
		"COMMENT_ENUM_VALUE": false,
		"DOC_MIN_LENGTH":     false,
	}

	for _, meta := range r.All() {
		id := meta.Rule.ID()
		if _, ok := want[id]; ok {
			want[id] = true
			if meta.Category != "COMMENTS" {
				t.Errorf("rule %s: category = %q, want COMMENTS", id, meta.Category)
			}
			if meta.Preset != lint.PresetNone {
				t.Errorf("rule %s: preset = %v, want PresetNone (category rule)", id, meta.Preset)
			}
		}
	}
	for id, seen := range want {
		if !seen {
			t.Errorf("rule %s not registered", id)
		}
	}
}

// TestResolve_CommentsNotInStandard guards that COMMENTS rules are opt-in: a
// STANDARD config must not pull them in.
func TestResolve_CommentsNotInStandard(t *testing.T) {
	r := lint.NewRegistry()
	RegisterAll(r)

	active := r.Resolve(&lint.Config{Presets: []string{"STANDARD"}})
	for _, meta := range active {
		if meta.Category == "COMMENTS" {
			t.Errorf("COMMENTS rule %s leaked into STANDARD preset", meta.Rule.ID())
		}
	}

	withComments := r.Resolve(&lint.Config{Presets: []string{"STANDARD", "COMMENTS"}})
	if len(withComments) != len(active)+5 {
		t.Errorf("STANDARD+COMMENTS = %d rules, want %d", len(withComments), len(active)+5)
	}
}

func TestRegisterAll_CompatibilityCategory(t *testing.T) {
	r := lint.NewRegistry()
	RegisterAll(r)

	want := map[string]bool{
		"NO_FIELD_WITHOUT_DEFAULT": false,
		"ENUM_DEFAULT_BEFORE_ADD":  false,
	}
	for _, meta := range r.All() {
		id := meta.Rule.ID()
		if _, ok := want[id]; ok {
			want[id] = true
			if meta.Category != "COMPATIBILITY" {
				t.Errorf("rule %s: category = %q, want COMPATIBILITY", id, meta.Category)
			}
		}
	}
	for id, seen := range want {
		if !seen {
			t.Errorf("rule %s not registered", id)
		}
	}
}

// TestResolve_CompatibilityNotInStandard guards that COMPATIBILITY is opt-in.
func TestResolve_CompatibilityNotInStandard(t *testing.T) {
	r := lint.NewRegistry()
	RegisterAll(r)
	for _, meta := range r.Resolve(&lint.Config{Presets: []string{"STANDARD"}}) {
		if meta.Category == "COMPATIBILITY" {
			t.Errorf("COMPATIBILITY rule %s leaked into STANDARD preset", meta.Rule.ID())
		}
	}
}

func TestRegisterAll_ConfluentCategory(t *testing.T) {
	r := lint.NewRegistry()
	RegisterAll(r)

	want := map[string]bool{
		"SUBJECT_NAMING_STRATEGY": false,
		"COMPATIBILITY_MODE_SET":  false,
	}
	for _, meta := range r.All() {
		id := meta.Rule.ID()
		if _, ok := want[id]; ok {
			want[id] = true
			if meta.Category != "CONFLUENT" {
				t.Errorf("rule %s: category = %q, want CONFLUENT", id, meta.Category)
			}
		}
	}
	for id, seen := range want {
		if !seen {
			t.Errorf("rule %s not registered", id)
		}
	}
}

func TestRegisterAll_TotalCount(t *testing.T) {
	r := lint.NewRegistry()
	RegisterAll(r)
	const want = 37 // 6 MINIMAL + 9 BASIC + 13 STANDARD + 5 COMMENTS + 2 COMPATIBILITY + 2 CONFLUENT
	if got := len(r.All()); got != want {
		t.Errorf("registered rule count = %d, want %d", got, want)
	}
}

func TestRegisterAll_NoDuplicateIDs(t *testing.T) {
	r := lint.NewRegistry()
	RegisterAll(r)

	seen := map[string]bool{}
	for _, meta := range r.All() {
		id := meta.Rule.ID()
		if seen[id] {
			t.Errorf("duplicate rule ID registered: %s", id)
		}
		seen[id] = true
	}
}
