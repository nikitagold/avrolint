package rules

import (
	"testing"

	"github.com/nikitagold/avrolint/lint"
)

func TestDecimalRequirePrecision(t *testing.T) {
	runRuleCases(t, &DecimalRequirePrecisionRule{}, []ruleCase{
		{
			name: "decimal with precision and scale — ok",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"amt","type":{"type":"bytes","logicalType":"decimal","precision":10,"scale":2}}
			]}`,
			want: 0,
		},
		{
			name: "decimal without precision — violation",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"amt","type":{"type":"bytes","logicalType":"decimal","scale":2}}
			]}`,
			want: 1,
		},
		{
			name: "non-decimal logical type — not applicable",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"ts","type":{"type":"long","logicalType":"timestamp-millis"}}
			]}`,
			want: 0,
		},
		{
			name: "nullable decimal in union without precision — violation",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"amt","type":["null",{"type":"bytes","logicalType":"decimal","scale":2}],"default":null}
			]}`,
			want: 1,
		},
	})
}

func TestDecimalRequireScale(t *testing.T) {
	runRuleCases(t, &DecimalRequireScaleRule{}, []ruleCase{
		{
			name: "decimal with scale — ok",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"amt","type":{"type":"bytes","logicalType":"decimal","precision":10,"scale":2}}
			]}`,
			want: 0,
		},
		{
			name: "decimal without scale — violation",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"amt","type":{"type":"bytes","logicalType":"decimal","precision":10}}
			]}`,
			want: 1,
		},
		{
			name: "decimal missing both — one scale violation here",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"amt","type":{"type":"bytes","logicalType":"decimal"}}
			]}`,
			want: 1,
		},
	})
}

func TestTimestampPrecision(t *testing.T) {
	runRuleCases(t, &TimestampPrecisionRule{}, []ruleCase{
		{
			name: "timestamp-millis with default preferred — ok",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"ts","type":{"type":"long","logicalType":"timestamp-millis"}}
			]}`,
			want: 0,
		},
		{
			name: "timestamp-micros with default preferred millis — violation",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"ts","type":{"type":"long","logicalType":"timestamp-micros"}}
			]}`,
			want: 1,
		},
		{
			name: "timestamp-micros allowed via preferred=micros — ok",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"ts","type":{"type":"long","logicalType":"timestamp-micros"}}
			]}`,
			config: lint.RuleConfig{"preferred": "micros"},
			want:   0,
		},
		{
			name: "non-temporal logical type — not applicable",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"amt","type":{"type":"bytes","logicalType":"decimal","precision":10,"scale":2}}
			]}`,
			want: 0,
		},
	})
}

func TestUUIDUseStringLogicalType(t *testing.T) {
	runRuleCases(t, &UUIDUseStringLogicalTypeRule{}, []ruleCase{
		{
			name: "uuid field with logicalType uuid — ok",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"userUuid","type":{"type":"string","logicalType":"uuid"}}
			]}`,
			want: 0,
		},
		{
			name: "uuid field as bare string — violation",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"userUuid","type":"string"}
			]}`,
			want: 1,
		},
		{
			name: "non-uuid string field — not applicable",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"name","type":"string"}
			]}`,
			want: 0,
		},
	})
}
