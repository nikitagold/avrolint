package rules

import (
	"testing"

	"github.com/nikitagold/avrolint/lint"
)

func TestSubjectNamingStrategy(t *testing.T) {
	runRuleCases(t, &SubjectNamingStrategyRule{}, []ruleCase{
		{
			name:   "topic strategy (default) — nothing to check",
			schema: `{"type":"record","name":"Foo","fields":[]}`,
			want:   0,
		},
		{
			name:   "record strategy with namespace — ok",
			schema: `{"type":"record","name":"Foo","namespace":"com.acme","fields":[]}`,
			config: lint.RuleConfig{"strategy": "record"},
			want:   0,
		},
		{
			name:   "record strategy without namespace — violation",
			schema: `{"type":"record","name":"Foo","fields":[]}`,
			config: lint.RuleConfig{"strategy": "record"},
			want:   1,
		},
		{
			name:   "topic_record strategy, dotted name carries namespace — ok",
			schema: `{"type":"record","name":"com.acme.Foo","fields":[]}`,
			config: lint.RuleConfig{"strategy": "topic_record"},
			want:   0,
		},
	})
}

func TestCompatibilityModeSet(t *testing.T) {
	runRuleCases(t, &CompatibilityModeSetRule{}, []ruleCase{
		{
			name:   "compatibility declared — ok",
			schema: `{"type":"record","name":"Foo","compatibility":"BACKWARD","fields":[]}`,
			want:   0,
		},
		{
			name:   "no compatibility property — violation",
			schema: `{"type":"record","name":"Foo","fields":[]}`,
			want:   1,
		},
		{
			name:   "empty compatibility value — violation",
			schema: `{"type":"record","name":"Foo","compatibility":"","fields":[]}`,
			want:   1,
		},
		{
			name:   "non-object root — not applicable",
			schema: `["null","string"]`,
			want:   0,
		},
	})
}
