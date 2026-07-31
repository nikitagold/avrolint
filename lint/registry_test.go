package lint

import "testing"

// Tests for Registry.Resolve — the set-algebra engine that decides which rules
// run for a given configuration.
//
// The preset hierarchy is: MINIMAL ⊂ BASIC ⊂ STANDARD
// Category rules (COMPATIBILITY, CONFLUENT, COMMENTS) sit outside the hierarchy
// and must be opted into explicitly.

func TestRegistry_PresetHierarchy(t *testing.T) {
	// Each tier in the hierarchy must include all rules from lower tiers.
	// This is the core invariant: passing STANDARD means passing BASIC and MINIMAL too.
	reg := NewRegistry()
	reg.Register(RuleMeta{Rule: &stubRule{"MINIMAL_RULE"}, Preset: PresetMinimal})
	reg.Register(RuleMeta{Rule: &stubRule{"BASIC_RULE"}, Preset: PresetBasic})
	reg.Register(RuleMeta{Rule: &stubRule{"STANDARD_RULE"}, Preset: PresetStandard})

	tests := []struct {
		preset  string
		include []string // must appear in resolved set
		exclude []string // must NOT appear in resolved set
	}{
		{
			preset:  "MINIMAL",
			include: []string{"MINIMAL_RULE"},
			exclude: []string{"BASIC_RULE", "STANDARD_RULE"},
		},
		{
			preset:  "BASIC",
			include: []string{"MINIMAL_RULE", "BASIC_RULE"},
			exclude: []string{"STANDARD_RULE"},
		},
		{
			preset:  "STANDARD",
			include: []string{"MINIMAL_RULE", "BASIC_RULE", "STANDARD_RULE"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.preset, func(t *testing.T) {
			cfg := configWithPresets(tt.preset)
			resolved := ruleIDs(reg.Resolve(cfg))

			for _, id := range tt.include {
				if !containsID(resolved, id) {
					t.Errorf("preset %s: rule %s must be included", tt.preset, id)
				}
			}
			for _, id := range tt.exclude {
				if containsID(resolved, id) {
					t.Errorf("preset %s: rule %s must NOT be included", tt.preset, id)
				}
			}
		})
	}
}

func TestRegistry_CategoryRulesRequireExplicitOptIn(t *testing.T) {
	// Category rules are orthogonal to the preset hierarchy.
	// STANDARD does not automatically activate COMPATIBILITY, CONFLUENT, or COMMENTS.
	// Each category must be listed in presets separately.
	reg := NewRegistry()
	reg.Register(RuleMeta{Rule: &stubRule{"STANDARD_RULE"}, Preset: PresetStandard})
	reg.Register(RuleMeta{Rule: &stubRule{"COMPAT_RULE"}, Category: "COMPATIBILITY"})
	reg.Register(RuleMeta{Rule: &stubRule{"CONFLUENT_RULE"}, Category: "CONFLUENT"})
	reg.Register(RuleMeta{Rule: &stubRule{"COMMENTS_RULE"}, Category: "COMMENTS"})

	t.Run("STANDARD preset does not include any category rules", func(t *testing.T) {
		resolved := ruleIDs(reg.Resolve(configWithPresets("STANDARD")))

		for _, id := range []string{"COMPAT_RULE", "CONFLUENT_RULE", "COMMENTS_RULE"} {
			if containsID(resolved, id) {
				t.Errorf("STANDARD must not activate category rule %s without explicit opt-in", id)
			}
		}
	})

	t.Run("adding COMPATIBILITY activates only COMPATIBILITY rules", func(t *testing.T) {
		resolved := ruleIDs(reg.Resolve(configWithPresets("STANDARD", "COMPATIBILITY")))

		if !containsID(resolved, "COMPAT_RULE") {
			t.Error("COMPAT_RULE must be active when COMPATIBILITY is in presets")
		}
		if containsID(resolved, "CONFLUENT_RULE") {
			t.Error("CONFLUENT_RULE must not be activated by COMPATIBILITY")
		}
	})

	t.Run("each category is independently activated", func(t *testing.T) {
		resolved := ruleIDs(reg.Resolve(configWithPresets("COMMENTS")))

		if !containsID(resolved, "COMMENTS_RULE") {
			t.Error("COMMENTS_RULE must be active when COMMENTS is in presets")
		}
		if containsID(resolved, "COMPAT_RULE") || containsID(resolved, "CONFLUENT_RULE") {
			t.Error("activating COMMENTS must not activate other categories")
		}
	})
}

func TestRegistry_ExceptRemovesSpecificRulesFromResult(t *testing.T) {
	// The except list is a set difference applied after preset resolution.
	// It removes named rules regardless of which preset added them.
	reg := NewRegistry()
	reg.Register(RuleMeta{Rule: &stubRule{"RULE_A"}, Preset: PresetStandard})
	reg.Register(RuleMeta{Rule: &stubRule{"RULE_B"}, Preset: PresetStandard})
	reg.Register(RuleMeta{Rule: &stubRule{"RULE_C"}, Preset: PresetStandard})

	cfg := &Config{
		Presets:    []string{"STANDARD"},
		Except:     []string{"RULE_B"},
		Rules:      map[string]RuleConfig{},
		IgnoreOnly: map[string][]string{},
	}
	resolved := ruleIDs(reg.Resolve(cfg))

	if !containsID(resolved, "RULE_A") {
		t.Error("RULE_A was not in except list and must remain active")
	}
	if containsID(resolved, "RULE_B") {
		t.Error("RULE_B is in except list and must be removed")
	}
	if !containsID(resolved, "RULE_C") {
		t.Error("RULE_C was not in except list and must remain active")
	}
}

func TestRegistry_ExceptWorksAcrossPresetsAndCategories(t *testing.T) {
	// except removes rules regardless of whether they came from a preset or a category.
	reg := NewRegistry()
	reg.Register(RuleMeta{Rule: &stubRule{"PRESET_RULE"}, Preset: PresetMinimal})
	reg.Register(RuleMeta{Rule: &stubRule{"COMPAT_RULE"}, Category: "COMPATIBILITY"})

	cfg := &Config{
		Presets:    []string{"MINIMAL", "COMPATIBILITY"},
		Except:     []string{"PRESET_RULE", "COMPAT_RULE"},
		Rules:      map[string]RuleConfig{},
		IgnoreOnly: map[string][]string{},
	}
	resolved := reg.Resolve(cfg)

	if len(resolved) != 0 {
		t.Errorf("all rules were in except list — resolved set must be empty, got %v", ruleIDs(resolved))
	}
}

func TestRegistry_MultiplePresetsProduceUnionWithoutDuplicates(t *testing.T) {
	// When multiple presets are listed, the resolved set is their union.
	// A rule that matches several tokens must still appear exactly once.
	reg := NewRegistry()
	reg.Register(RuleMeta{Rule: &stubRule{"MINIMAL_RULE"}, Preset: PresetMinimal})
	reg.Register(RuleMeta{Rule: &stubRule{"COMPAT_RULE"}, Category: "COMPATIBILITY"})

	cfg := configWithPresets("MINIMAL", "COMPATIBILITY")
	resolved := reg.Resolve(cfg)
	ids := ruleIDs(resolved)

	for _, want := range []string{"MINIMAL_RULE", "COMPAT_RULE"} {
		if !containsID(ids, want) {
			t.Errorf("expected %s in union result", want)
		}
	}

	seen := map[string]int{}
	for _, id := range ids {
		seen[id]++
	}
	for id, count := range seen {
		if count > 1 {
			t.Errorf("rule %s appears %d times in resolved set — duplicates are not allowed", id, count)
		}
	}
}

func TestRegistry_UnknownPresetTokenActivatesNoRules(t *testing.T) {
	// A typo or unsupported preset name must silently resolve to nothing,
	// not to all rules or a panic. Users who misspell a preset get no
	// rules and should notice from the output.
	reg := NewRegistry()
	reg.Register(RuleMeta{Rule: &stubRule{"RULE"}, Preset: PresetStandard})

	resolved := reg.Resolve(configWithPresets("STANDART")) // intentional typo
	if len(resolved) != 0 {
		t.Errorf("unknown preset must resolve to 0 rules, got %d: %v", len(resolved), ruleIDs(resolved))
	}
}

func TestRegistry_UnknownTokens_ReturnsTypos(t *testing.T) {
	// UnknownTokens must identify preset names that do not match any known
	// preset or registered category so callers can warn the user.
	reg := NewRegistry()
	reg.Register(RuleMeta{Rule: &stubRule{"RULE"}, Preset: PresetStandard})
	reg.Register(RuleMeta{Rule: &stubRule{"COMPAT"}, Category: "COMPATIBILITY"})

	unknown := reg.UnknownTokens(configWithPresets("STANDART", "STANDARD", "COMPATIBILITY", "BOGUS"))
	if len(unknown) != 2 {
		t.Fatalf("expected 2 unknown tokens, got %d: %v", len(unknown), unknown)
	}
	// Order matches cfg.Presets order.
	if unknown[0] != "STANDART" || unknown[1] != "BOGUS" {
		t.Errorf("unexpected unknown tokens: %v", unknown)
	}
}

func TestRegistry_UnknownTokens_EmptyWhenAllKnown(t *testing.T) {
	reg := NewRegistry()
	reg.Register(RuleMeta{Rule: &stubRule{"RULE"}, Preset: PresetStandard})

	unknown := reg.UnknownTokens(configWithPresets("MINIMAL", "BASIC", "STANDARD"))
	if len(unknown) != 0 {
		t.Errorf("expected no unknown tokens, got: %v", unknown)
	}
}

func TestRegistry_All_ReturnsEveryRegisteredRule(t *testing.T) {
	// All() is used by "avrolint config ls-lint-rules" to list available rules.
	// It must return every rule regardless of preset or category.
	reg := NewRegistry()
	reg.Register(RuleMeta{Rule: &stubRule{"MINIMAL_RULE"}, Preset: PresetMinimal})
	reg.Register(RuleMeta{Rule: &stubRule{"COMPAT_RULE"}, Category: "COMPATIBILITY"})

	all := reg.All()
	if len(all) != 2 {
		t.Fatalf("All() returned %d rules, want 2", len(all))
	}
}

// configWithPresets builds a minimal Config for testing preset resolution.
func configWithPresets(presets ...string) *Config {
	return &Config{
		Presets:    presets,
		Rules:      map[string]RuleConfig{},
		IgnoreOnly: map[string][]string{},
	}
}
