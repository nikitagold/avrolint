package rules

import "testing"

func TestRequireDefaultForNullable(t *testing.T) {
	runRuleCases(t, &RequireDefaultForNullableRule{}, []ruleCase{
		{
			name: "nullable union with null default — ok",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"x","type":["null","string"],"default":null}
			]}`,
			want: 0,
		},
		{
			name: "nullable union without default — violation",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"x","type":["null","string"]}
			]}`,
			want: 1,
		},
		{
			name: "non-nullable field without default — not this rule's concern",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"x","type":"string"}
			]}`,
			want: 0,
		},
		{
			name: "non-null union without default — not this rule's concern",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"x","type":["string","int"]}
			]}`,
			want: 0,
		},
		{
			name: "nested record nullable field without default — violation",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"inner","type":{"type":"record","name":"Bar","fields":[
					{"name":"y","type":["null","int"]}
				]}}
			]}`,
			want: 1,
		},
	})
}

func TestNullFirstInUnion(t *testing.T) {
	runRuleCases(t, &NullFirstInUnionRule{}, []ruleCase{
		{
			name: "null first — ok",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"x","type":["null","string"],"default":null}
			]}`,
			want: 0,
		},
		{
			name: "null second — violation",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"x","type":["string","null"]}
			]}`,
			want: 1,
		},
		{
			name: "union without null — not applicable",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"x","type":["string","int"]}
			]}`,
			want: 0,
		},
		{
			name: "non-union field — not applicable",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"x","type":"string"}
			]}`,
			want: 0,
		},
	})
}

func TestNoFieldNamedType(t *testing.T) {
	runRuleCases(t, &NoFieldNamedTypeRule{}, []ruleCase{
		{
			name: "no field named type — ok",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"kind","type":"string"}
			]}`,
			want: 0,
		},
		{
			name: "field named type — violation",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"type","type":"string"}
			]}`,
			want: 1,
		},
	})
}

func TestNoRecursiveTypes(t *testing.T) {
	runRuleCases(t, &NoRecursiveTypesRule{}, []ruleCase{
		{
			name: "acyclic — ok",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"bar","type":{"type":"record","name":"Bar","fields":[
					{"name":"x","type":"string"}
				]}}
			]}`,
			want: 0,
		},
		{
			name: "self reference through nullable union — violation",
			schema: `{"type":"record","name":"Node","fields":[
				{"name":"next","type":["null","Node"],"default":null}
			]}`,
			want: 1,
		},
		{
			name: "self reference through array — violation",
			schema: `{"type":"record","name":"Tree","fields":[
				{"name":"children","type":{"type":"array","items":"Tree"}}
			]}`,
			want: 1,
		},
		{
			name: "mutual recursion A->B->A — two violations",
			schema: `{"type":"record","name":"A","fields":[
				{"name":"b","type":{"type":"record","name":"B","fields":[
					{"name":"a","type":["null","A"],"default":null}
				]}}
			]}`,
			want: 2,
		},
		{
			name: "reference to undefined/external type — no false positive",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"ext","type":["null","SomeExternalType"],"default":null}
			]}`,
			want: 0,
		},
		{
			name: "record ref inside map value — cycle detected",
			schema: `{"type":"record","name":"Node","fields":[
				{"name":"children","type":{"type":"map","values":"Node"}}
			]}`,
			want: 1,
		},
	})
}

func TestNoBareBytes(t *testing.T) {
	runRuleCases(t, &NoBareBytesRule{}, []ruleCase{
		{
			name: "decimal (logical) bytes — ok",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"amt","type":{"type":"bytes","logicalType":"decimal","precision":10,"scale":2}}
			]}`,
			want: 0,
		},
		{
			name: "bare bytes field — violation",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"blob","type":"bytes"}
			]}`,
			want: 1,
		},
		{
			name: "bare bytes in nullable union — violation",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"blob","type":["null","bytes"],"default":null}
			]}`,
			want: 1,
		},
		{
			name: "bare bytes in array element (no nested record) — violation",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"blobs","type":{"type":"array","items":"bytes"}}
			]}`,
			want: 1,
		},
		{
			name: "bytes inside a nested record — reported once, on the nested field only",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"items","type":{"type":"array","items":{"type":"record","name":"Bar","fields":[
					{"name":"blob","type":"bytes"}
				]}}}
			]}`,
			want: 1,
		},
	})
}

func TestNoBareIntForDates(t *testing.T) {
	runRuleCases(t, &NoBareIntForDatesRule{}, []ruleCase{
		{
			name: "createdAt as bare long — violation",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"createdAt","type":"long"}
			]}`,
			want: 1,
		},
		{
			name: "createdAt as timestamp-millis — ok",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"createdAt","type":{"type":"long","logicalType":"timestamp-millis"}}
			]}`,
			want: 0,
		},
		{
			name: "eventDate as bare int — violation",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"eventDate","type":"int"}
			]}`,
			want: 1,
		},
		{
			name: "non-date long field — not applicable",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"amount","type":"long"}
			]}`,
			want: 0,
		},
	})
}

func TestFieldsHaveDefault(t *testing.T) {
	runRuleCases(t, &FieldsHaveDefaultRule{}, []ruleCase{
		{
			name: "all fields have defaults — ok",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"x","type":"string","default":""},{"name":"y","type":"int","default":0}
			]}`,
			want: 0,
		},
		{
			name: "one field without default — violation",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"x","type":"string","default":""},{"name":"y","type":"int"}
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
