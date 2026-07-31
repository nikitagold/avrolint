package rules

import "testing"

func TestNoFieldWithoutDefault(t *testing.T) {
	runRuleCases(t, &NoFieldWithoutDefaultRule{}, []ruleCase{
		{
			name: "all fields have defaults — ok",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"x","type":"string","default":""}
			]}`,
			want: 0,
		},
		{
			name: "field without default — violation",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"x","type":"string"}
			]}`,
			want: 1,
		},
		{
			name: "explicit null default counts — ok",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"x","type":["null","string"],"default":null}
			]}`,
			want: 0,
		},
	})
}

func TestEnumDefaultBeforeAdd(t *testing.T) {
	runRuleCases(t, &EnumDefaultBeforeAddRule{}, []ruleCase{
		{
			name:   "enum with default — ok",
			schema: `{"type":"enum","name":"S","symbols":["NEW","DONE"],"default":"NEW"}`,
			want:   0,
		},
		{
			name:   "enum without default — violation",
			schema: `{"type":"enum","name":"S","symbols":["NEW","DONE"]}`,
			want:   1,
		},
	})
}
