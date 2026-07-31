package rules

import (
	"testing"

	"github.com/nikitagold/avrolint/lint"
)

func TestEnumRequireDefault(t *testing.T) {
	runRuleCases(t, &EnumRequireDefaultRule{}, []ruleCase{
		{
			name:   "enum with default — ok",
			schema: `{"type":"enum","name":"Color","symbols":["RED","GREEN"],"default":"RED"}`,
			want:   0,
		},
		{
			name:   "enum without default — violation",
			schema: `{"type":"enum","name":"Color","symbols":["RED","GREEN"]}`,
			want:   1,
		},
		{
			name: "enum nested in record field — violation",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"c","type":{"type":"enum","name":"Color","symbols":["RED"]}}
			]}`,
			want: 1,
		},
		{
			name: "enum nested in array, no default — violation",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"cs","type":{"type":"array","items":{"type":"enum","name":"Color","symbols":["RED"]}}}
			]}`,
			want: 1,
		},
		{
			name: "enum as map value, no default — violation",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"cs","type":{"type":"map","values":{"type":"enum","name":"Color","symbols":["RED"]}}}
			]}`,
			want: 1,
		},
		{
			name:   "default not in symbols — violation",
			schema: `{"type":"enum","name":"Color","symbols":["RED","GREEN"],"default":"BLUE"}`,
			want:   1,
		},
	})
}

func TestEnumDefaultIsUnknown(t *testing.T) {
	runRuleCases(t, &EnumDefaultIsUnknownRule{}, []ruleCase{
		{
			name:   "default UNKNOWN — ok",
			schema: `{"type":"enum","name":"S","symbols":["UNKNOWN","NEW"],"default":"UNKNOWN"}`,
			want:   0,
		},
		{
			name:   "default not a sentinel — violation",
			schema: `{"type":"enum","name":"S","symbols":["NEW","DONE"],"default":"NEW"}`,
			want:   1,
		},
		{
			name:   "custom allowed_values via config — ok",
			schema: `{"type":"enum","name":"S","symbols":["NONE","NEW"],"default":"NONE"}`,
			config: lint.RuleConfig{"allowed_values": []any{"NONE"}},
			want:   0,
		},
		{
			name:   "no default — not this rule's concern",
			schema: `{"type":"enum","name":"S","symbols":["NEW","DONE"]}`,
			want:   0,
		},
	})
}

func TestEnumValuePrefix(t *testing.T) {
	runRuleCases(t, &EnumValuePrefixRule{}, []ruleCase{
		{
			name:   "all symbols prefixed — ok",
			schema: `{"type":"enum","name":"OrderStatus","symbols":["ORDER_STATUS_NEW","ORDER_STATUS_DONE"],"default":"ORDER_STATUS_NEW"}`,
			want:   0,
		},
		{
			name:   "missing prefix — violation per symbol",
			schema: `{"type":"enum","name":"OrderStatus","symbols":["NEW","ORDER_STATUS_DONE"],"default":"ORDER_STATUS_DONE"}`,
			want:   1,
		},
	})
}

func TestNoSingleValueEnum(t *testing.T) {
	runRuleCases(t, &NoSingleValueEnumRule{}, []ruleCase{
		{
			name:   "two symbols — ok",
			schema: `{"type":"enum","name":"S","symbols":["NEW","DONE"],"default":"NEW"}`,
			want:   0,
		},
		{
			name:   "single symbol — violation",
			schema: `{"type":"enum","name":"S","symbols":["ONLY"],"default":"ONLY"}`,
			want:   1,
		},
	})
}
