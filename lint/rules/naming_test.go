package rules

import (
	"testing"

	"github.com/nikitagold/avrolint/lint"
)

func TestRecordNamingConvention(t *testing.T) {
	runRuleCases(t, &RecordNamingConventionRule{}, []ruleCase{
		{
			name:   "PascalCase record — ok",
			schema: `{"type":"record","name":"PaymentEvent","fields":[]}`,
			want:   0,
		},
		{
			name:   "dotted name, PascalCase simple name — ok",
			schema: `{"type":"record","name":"com.acme.PaymentEvent","fields":[]}`,
			want:   0,
		},
		{
			name:   "snake_case record — violation",
			schema: `{"type":"record","name":"payment_event","fields":[]}`,
			want:   1,
		},
		{
			name:   "snake_case allowed via config — ok",
			schema: `{"type":"record","name":"payment_event","fields":[]}`,
			config: lint.RuleConfig{"style": "snake_case"},
			want:   0,
		},
		{
			name: "nested record also checked — violation",
			schema: `{"type":"record","name":"Outer","fields":[
				{"name":"inner","type":{"type":"record","name":"bad_inner","fields":[
					{"name":"x","type":"string"}
				]}}
			]}`,
			want: 1,
		},
	})
}

func TestFieldNamingConvention(t *testing.T) {
	runRuleCases(t, &FieldNamingConventionRule{}, []ruleCase{
		{
			name: "camelCase fields — ok",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"userId","type":"string"},{"name":"createdAt","type":"long"}
			]}`,
			want: 0,
		},
		{
			name: "snake_case field — violation",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"user_id","type":"string"}
			]}`,
			want: 1,
		},
		{
			name: "snake_case allowed via config — ok",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"user_id","type":"string"}
			]}`,
			config: lint.RuleConfig{"style": "snake_case"},
			want:   0,
		},
		{
			name: "unknown style in config falls back to camelCase default — violation",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"user_id","type":"string"}
			]}`,
			config: lint.RuleConfig{"style": "kebab-case"},
			want:   1,
		},
	})
}

func TestEnumNamingConvention(t *testing.T) {
	runRuleCases(t, &EnumNamingConventionRule{}, []ruleCase{
		{
			name:   "PascalCase enum — ok",
			schema: `{"type":"enum","name":"OrderStatus","symbols":["NEW"],"default":"NEW"}`,
			want:   0,
		},
		{
			name:   "lowercase enum — violation",
			schema: `{"type":"enum","name":"orderStatus","symbols":["NEW"],"default":"NEW"}`,
			want:   1,
		},
	})
}

func TestEnumValueNamingConvention(t *testing.T) {
	runRuleCases(t, &EnumValueNamingConventionRule{}, []ruleCase{
		{
			name:   "UPPER_SNAKE_CASE symbols — ok",
			schema: `{"type":"enum","name":"S","symbols":["NEW","IN_PROGRESS"],"default":"NEW"}`,
			want:   0,
		},
		{
			name:   "two bad symbols — two violations",
			schema: `{"type":"enum","name":"S","symbols":["new","inProgress","DONE"],"default":"DONE"}`,
			want:   2,
		},
	})
}

func TestNamespaceLowercase(t *testing.T) {
	runRuleCases(t, &NamespaceLowercaseRule{}, []ruleCase{
		{
			name:   "lowercase namespace — ok",
			schema: `{"type":"record","name":"Foo","namespace":"com.acme.payments","fields":[]}`,
			want:   0,
		},
		{
			name:   "mixed-case namespace — violation",
			schema: `{"type":"record","name":"Foo","namespace":"com.Acme.Payments","fields":[]}`,
			want:   1,
		},
		{
			name:   "uppercase in dotted name prefix — violation",
			schema: `{"type":"record","name":"com.Acme.Foo","fields":[]}`,
			want:   1,
		},
		{
			name:   "no namespace — not applicable",
			schema: `{"type":"record","name":"Foo","fields":[]}`,
			want:   0,
		},
		{
			name:   "top-level enum with mixed-case namespace — violation",
			schema: `{"type":"enum","name":"Color","namespace":"com.Acme","symbols":["RED"],"default":"RED"}`,
			want:   1,
		},
	})
}

func TestNamespaceReverseDomain(t *testing.T) {
	runRuleCases(t, &NamespaceReverseDomainRule{}, []ruleCase{
		{
			name:   "reverse-domain namespace — ok",
			schema: `{"type":"record","name":"Foo","namespace":"com.acme.payments","fields":[]}`,
			want:   0,
		},
		{
			name:   "two segments — ok",
			schema: `{"type":"record","name":"Foo","namespace":"com.acme","fields":[]}`,
			want:   0,
		},
		{
			name:   "single segment — violation",
			schema: `{"type":"record","name":"Foo","namespace":"payments","fields":[]}`,
			want:   1,
		},
		{
			name:   "no namespace — not applicable",
			schema: `{"type":"record","name":"Foo","fields":[]}`,
			want:   0,
		},
	})
}

func TestFileMatchRecordName(t *testing.T) {
	runRuleCases(t, &FileMatchRecordNameRule{}, []ruleCase{
		{
			name:   "file matches record — ok",
			schema: `{"type":"record","name":"PaymentEvent","fields":[]}`,
			file:   "schemas/PaymentEvent.avsc",
			want:   0,
		},
		{
			name:   "dotted record name, file matches simple name — ok",
			schema: `{"type":"record","name":"com.acme.PaymentEvent","fields":[]}`,
			file:   "PaymentEvent.avsc",
			want:   0,
		},
		{
			name:   "file does not match — violation",
			schema: `{"type":"record","name":"PaymentEvent","fields":[]}`,
			file:   "Other.avsc",
			want:   1,
		},
		{
			name:   "non-record root — not applicable",
			schema: `{"type":"enum","name":"Color","symbols":["RED"],"default":"RED"}`,
			file:   "Color.avsc",
			want:   0,
		},
	})
}
