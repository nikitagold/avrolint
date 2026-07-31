package rules

import (
	"testing"

	"github.com/nikitagold/avrolint/lint"
)

func TestCommentRecord(t *testing.T) {
	runRuleCases(t, &CommentRecordRule{}, []ruleCase{
		{
			name:   "record with doc — ok",
			schema: `{"type":"record","name":"Foo","doc":"An event.","fields":[]}`,
			want:   0,
		},
		{
			name:   "record without doc — violation",
			schema: `{"type":"record","name":"Foo","fields":[]}`,
			want:   1,
		},
		{
			name:   "whitespace-only doc — violation",
			schema: `{"type":"record","name":"Foo","doc":"   ","fields":[]}`,
			want:   1,
		},
		{
			name:   "non-record root — not applicable",
			schema: `{"type":"enum","name":"Color","symbols":["RED"],"default":"RED"}`,
			want:   0,
		},
	})
}

func TestCommentField(t *testing.T) {
	runRuleCases(t, &CommentFieldRule{}, []ruleCase{
		{
			name: "all fields documented — ok",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"x","type":"string","doc":"the x"}
			]}`,
			want: 0,
		},
		{
			name: "one undocumented field — violation",
			schema: `{"type":"record","name":"Foo","fields":[
				{"name":"x","type":"string","doc":"the x"},{"name":"y","type":"int"}
			]}`,
			want: 1,
		},
	})
}

func TestCommentEnum(t *testing.T) {
	runRuleCases(t, &CommentEnumRule{}, []ruleCase{
		{
			name:   "enum with doc — ok",
			schema: `{"type":"enum","name":"S","doc":"a status","symbols":["NEW"],"default":"NEW"}`,
			want:   0,
		},
		{
			name:   "enum without doc — violation",
			schema: `{"type":"enum","name":"S","symbols":["NEW"],"default":"NEW"}`,
			want:   1,
		},
	})
}

func TestCommentEnumValue(t *testing.T) {
	runRuleCases(t, &CommentEnumValueRule{}, []ruleCase{
		{
			name:   "all symbols mentioned in doc — ok",
			schema: `{"type":"enum","name":"S","doc":"NEW means new, DONE means finished","symbols":["NEW","DONE"],"default":"NEW"}`,
			want:   0,
		},
		{
			name:   "one symbol not mentioned — violation",
			schema: `{"type":"enum","name":"S","doc":"NEW means new","symbols":["NEW","DONE"],"default":"NEW"}`,
			want:   1,
		},
		{
			name:   "empty doc — left to COMMENT_ENUM, no D-04 violation",
			schema: `{"type":"enum","name":"S","symbols":["NEW","DONE"],"default":"NEW"}`,
			want:   0,
		},
		{
			name:   "symbol appears only as substring of longer word — violation",
			schema: `{"type":"enum","name":"S","doc":"process RENEWAL and DONE","symbols":["NEW","DONE"],"default":"NEW"}`,
			want:   1,
		},
	})
}

func TestDocMinLength(t *testing.T) {
	runRuleCases(t, &DocMinLengthRule{}, []ruleCase{
		{
			name:   "doc long enough — ok",
			schema: `{"type":"record","name":"Foo","doc":"A sufficiently long description.","fields":[]}`,
			want:   0,
		},
		{
			name:   "doc too short — violation",
			schema: `{"type":"record","name":"Foo","doc":"short","fields":[]}`,
			want:   1,
		},
		{
			name:   "empty doc — skipped (presence rules own it)",
			schema: `{"type":"record","name":"Foo","fields":[]}`,
			want:   0,
		},
		{
			name: "custom min_length via config — ok",
			schema: `{"type":"record","name":"Foo","doc":"short","fields":[
				{"name":"x","type":"string","doc":"the x value"}
			]}`,
			config: lint.RuleConfig{"min_length": 3},
			want:   0,
		},
		{
			name: "short field doc — violation",
			schema: `{"type":"record","name":"Foo","doc":"A long enough record doc here","fields":[
				{"name":"x","type":"string","doc":"x"}
			]}`,
			want: 1,
		},
	})
}
