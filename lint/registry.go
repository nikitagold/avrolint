package lint

import "strings"

// Registry holds all known rules and resolves the active set for a given config.
type Registry struct {
	rules []RuleMeta
}

func NewRegistry() *Registry {
	return &Registry{}
}

// Register adds a rule to the registry.
// Called during initialisation — for built-in rules and custom ones alike.
func (r *Registry) Register(meta RuleMeta) {
	r.rules = append(r.rules, meta)
}

// All returns every registered rule (used by ls-lint-rules).
func (r *Registry) All() []RuleMeta {
	result := make([]RuleMeta, len(r.rules))
	copy(result, r.rules)
	return result
}

// Resolve returns the active rule set for cfg using set algebra:
//
//	union of all preset/category expansions  minus  cfg.Except
func (r *Registry) Resolve(cfg *Config) []RuleMeta {
	if cfg == nil {
		cfg = DefaultConfig()
	}

	seen := make(map[string]bool, len(r.rules))
	var active []RuleMeta

	for _, token := range cfg.Presets {
		token = strings.ToUpper(strings.TrimSpace(token))
		for _, meta := range r.rules {
			id := meta.Rule.ID()
			if seen[id] {
				continue
			}
			if ruleMatchesToken(meta, token) {
				seen[id] = true
				active = append(active, meta)
			}
		}
	}

	if len(cfg.Except) == 0 {
		return active
	}

	exceptSet := make(map[string]bool, len(cfg.Except))
	for _, id := range cfg.Except {
		exceptSet[id] = true
	}

	result := active[:0]
	for _, meta := range active {
		if !exceptSet[meta.Rule.ID()] {
			result = append(result, meta)
		}
	}
	return result
}

// UnknownTokens returns any tokens in cfg.Presets that do not match a known
// preset name or any registered rule's category. Used to warn users about typos.
func (r *Registry) UnknownTokens(cfg *Config) []string {
	known := map[string]bool{
		PresetMinimal.String():  true,
		PresetBasic.String():    true,
		PresetStandard.String(): true,
	}
	for _, meta := range r.rules {
		if meta.Category != "" {
			known[strings.ToUpper(meta.Category)] = true
		}
	}
	seen := make(map[string]bool)
	var unknown []string
	for _, token := range cfg.Presets {
		normalized := strings.ToUpper(strings.TrimSpace(token))
		if !known[normalized] && !seen[normalized] {
			seen[normalized] = true
			unknown = append(unknown, token)
		}
	}
	return unknown
}

// ruleMatchesToken returns true if meta belongs to the preset/category named by token.
// Preset tokens are hierarchical: STANDARD includes BASIC which includes MINIMAL.
func ruleMatchesToken(meta RuleMeta, token string) bool {
	switch token {
	case PresetMinimal.String():
		return meta.Preset == PresetMinimal
	case PresetBasic.String():
		return meta.Preset == PresetMinimal || meta.Preset == PresetBasic
	case PresetStandard.String():
		return meta.Preset == PresetMinimal || meta.Preset == PresetBasic || meta.Preset == PresetStandard
	default:
		// category match (COMPATIBILITY, CONFLUENT, COMMENTS, custom)
		return strings.EqualFold(meta.Category, token)
	}
}
