package rules

import "testing"

func TestRequireNamespace(t *testing.T) {
	runRuleCases(t, &RequireNamespaceRule{}, []ruleCase{
		{
			name:   "explicit namespace — ok",
			schema: `{"type":"record","name":"Foo","namespace":"com.acme","fields":[]}`,
			want:   0,
		},
		{
			name:   "dotted name carries namespace — ok",
			schema: `{"type":"record","name":"com.acme.Foo","fields":[]}`,
			want:   0,
		},
		{
			name:   "no namespace — violation",
			schema: `{"type":"record","name":"Foo","fields":[]}`,
			want:   1,
		},
		{
			name:   "empty namespace string — violation",
			schema: `{"type":"record","name":"Foo","namespace":"","fields":[]}`,
			want:   1,
		},
		{
			name:   "non-record root — out of scope, no violation",
			schema: `{"type":"enum","name":"Color","symbols":["RED"],"default":"RED"}`,
			want:   0,
		},
	})
}

func TestSingleRootRecord(t *testing.T) {
	runRuleCases(t, &SingleRootRecordRule{}, []ruleCase{
		{
			name:   "record root — ok",
			schema: `{"type":"record","name":"Foo","fields":[]}`,
			want:   0,
		},
		{
			name:   "enum root — violation",
			schema: `{"type":"enum","name":"Color","symbols":["RED"],"default":"RED"}`,
			want:   1,
		},
		{
			name:   "union root — violation",
			schema: `["null","string"]`,
			want:   1,
		},
		{
			name:   "array root — violation",
			schema: `{"type":"array","items":"string"}`,
			want:   1,
		},
	})
}

func TestNoEmptyRecord(t *testing.T) {
	runRuleCases(t, &NoEmptyRecordRule{}, []ruleCase{
		{
			name:   "record with a field — ok",
			schema: `{"type":"record","name":"Foo","fields":[{"name":"x","type":"string"}]}`,
			want:   0,
		},
		{
			name:   "empty record — violation",
			schema: `{"type":"record","name":"Foo","fields":[]}`,
			want:   1,
		},
		{
			name: "empty nested record — violation",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"inner","type":{"type":"record","name":"Bar","fields":[]}}
			]}`,
			want: 1,
		},
	})
}

func TestNoInlineComplexTypes(t *testing.T) {
	runRuleCases(t, &NoInlineComplexTypesRule{}, []ruleCase{
		{
			name: "primitive fields only — ok",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"x","type":"string"}
			]}`,
			want: 0,
		},
		{
			name: "inline nested record — violation",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"inner","type":{"type":"record","name":"Bar","fields":[
					{"name":"y","type":"string"}
				]}}
			]}`,
			want: 1,
		},
		{
			name: "inline enum — violation",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"c","type":{"type":"enum","name":"Color","symbols":["RED"],"default":"RED"}}
			]}`,
			want: 1,
		},
		{
			name:   "top-level enum root — not nested, ok",
			schema: `{"type":"enum","name":"Color","symbols":["RED"],"default":"RED"}`,
			want:   0,
		},
		{
			name: "reference (not inline) — ok",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"ref","type":"SomeNamedType"}
			]}`,
			want: 0,
		},
	})
}

func TestRequireVersion(t *testing.T) {
	runRuleCases(t, &RequireVersionRule{}, []ruleCase{
		{
			name: "string version field — ok",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"version","type":"string","default":"1.0.0"}
			]}`,
			want: 0,
		},
		{
			name: "no version field — violation",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"x","type":"string"}
			]}`,
			want: 1,
		},
		{
			name: "version field of wrong type — violation",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"version","type":"int","default":1}
			]}`,
			want: 1,
		},
		{
			name:   "non-record root — not applicable",
			schema: `{"type":"enum","name":"Color","symbols":["RED"],"default":"RED"}`,
			want:   0,
		},
	})
}

func TestVersionSemverFormat(t *testing.T) {
	runRuleCases(t, &VersionSemverFormatRule{}, []ruleCase{
		{
			name: "semver default — ok",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"version","type":"string","default":"1.0.0"}
			]}`,
			want: 0,
		},
		{
			name: "non-semver default — violation",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"version","type":"string","default":"v1"}
			]}`,
			want: 1,
		},
		{
			name: "version field without default — not applicable",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"version","type":"string"}
			]}`,
			want: 0,
		},
		{
			name: "no version field — not applicable",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"x","type":"string"}
			]}`,
			want: 0,
		},
	})
}
