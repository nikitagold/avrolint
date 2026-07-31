package rules

import (
	"testing"

	"github.com/nikitagold/avrolint/lint"
)

// mustParse parses inline schema JSON for rule tests, failing the test on error.
// The file path defaults to "<test>"; pass a non-empty file to override it (needed
// by rules that inspect Schema.FilePath, e.g. FILE_MATCH_RECORD_NAME).
func mustParse(t *testing.T, src, file string) *lint.Schema {
	t.Helper()
	if file == "" {
		file = "<test>"
	}
	s, err := lint.ParseSchemaBytes([]byte(src), file)
	if err != nil {
		t.Fatalf("mustParse: %v", err)
	}
	return s
}

// runRuleCases runs a standard table of (name, schema, want-count) cases.
func runRuleCases(t *testing.T, rule lint.Rule, cases []ruleCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := mustParse(t, tc.schema, tc.file)
			got := rule.Check(s, tc.config)
			if len(got) != tc.want {
				t.Errorf("got %d violations, want %d: %+v", len(got), tc.want, got)
			}
		})
	}
}

type ruleCase struct {
	name   string
	schema string
	file   string // overrides Schema.FilePath when non-empty
	config lint.RuleConfig
	want   int
}
