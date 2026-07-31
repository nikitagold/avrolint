package rules

import "github.com/nikitagold/avrolint/lint"

// RegisterAll registers all built-in rules into r.
// Rules are added in preset order: MINIMAL → BASIC → STANDARD → categories.
// Call this once during program initialisation:
//
//	registry := lint.NewRegistry()
//	rules.RegisterAll(registry)
func RegisterAll(r *lint.Registry) {
	// MINIMAL — violations cause runtime errors or broken compatibility.
	r.Register(lint.RuleMeta{Rule: &RequireNamespaceRule{}, Preset: lint.PresetMinimal})
	r.Register(lint.RuleMeta{Rule: &RequireDefaultForNullableRule{}, Preset: lint.PresetMinimal})
	r.Register(lint.RuleMeta{Rule: &NullFirstInUnionRule{}, Preset: lint.PresetMinimal})
	r.Register(lint.RuleMeta{Rule: &EnumRequireDefaultRule{}, Preset: lint.PresetMinimal})
	r.Register(lint.RuleMeta{Rule: &DecimalRequirePrecisionRule{}, Preset: lint.PresetMinimal})
	r.Register(lint.RuleMeta{Rule: &DecimalRequireScaleRule{}, Preset: lint.PresetMinimal})

	// BASIC = MINIMAL + naming and structure conventions.
	r.Register(lint.RuleMeta{Rule: &RecordNamingConventionRule{}, Preset: lint.PresetBasic})
	r.Register(lint.RuleMeta{Rule: &FieldNamingConventionRule{}, Preset: lint.PresetBasic})
	r.Register(lint.RuleMeta{Rule: &EnumNamingConventionRule{}, Preset: lint.PresetBasic})
	r.Register(lint.RuleMeta{Rule: &EnumValueNamingConventionRule{}, Preset: lint.PresetBasic})
	r.Register(lint.RuleMeta{Rule: &NamespaceLowercaseRule{}, Preset: lint.PresetBasic})
	r.Register(lint.RuleMeta{Rule: &SingleRootRecordRule{}, Preset: lint.PresetBasic})
	r.Register(lint.RuleMeta{Rule: &NoEmptyRecordRule{}, Preset: lint.PresetBasic})
	r.Register(lint.RuleMeta{Rule: &NoFieldNamedTypeRule{}, Preset: lint.PresetBasic})
	r.Register(lint.RuleMeta{Rule: &NoRecursiveTypesRule{}, Preset: lint.PresetBasic})

	// STANDARD = BASIC + design and evolution best practices.
	r.Register(lint.RuleMeta{Rule: &NamespaceReverseDomainRule{}, Preset: lint.PresetStandard})
	r.Register(lint.RuleMeta{Rule: &FileMatchRecordNameRule{}, Preset: lint.PresetStandard})
	r.Register(lint.RuleMeta{Rule: &NoInlineComplexTypesRule{}, Preset: lint.PresetStandard})
	r.Register(lint.RuleMeta{Rule: &RequireVersionRule{}, Preset: lint.PresetStandard})
	r.Register(lint.RuleMeta{Rule: &VersionSemverFormatRule{}, Preset: lint.PresetStandard})
	r.Register(lint.RuleMeta{Rule: &NoBareBytesRule{}, Preset: lint.PresetStandard})
	r.Register(lint.RuleMeta{Rule: &NoBareIntForDatesRule{}, Preset: lint.PresetStandard})
	r.Register(lint.RuleMeta{Rule: &FieldsHaveDefaultRule{}, Preset: lint.PresetStandard})
	r.Register(lint.RuleMeta{Rule: &EnumDefaultIsUnknownRule{}, Preset: lint.PresetStandard})
	r.Register(lint.RuleMeta{Rule: &EnumValuePrefixRule{}, Preset: lint.PresetStandard})
	r.Register(lint.RuleMeta{Rule: &NoSingleValueEnumRule{}, Preset: lint.PresetStandard})
	r.Register(lint.RuleMeta{Rule: &TimestampPrecisionRule{}, Preset: lint.PresetStandard})
	r.Register(lint.RuleMeta{Rule: &UUIDUseStringLogicalTypeRule{}, Preset: lint.PresetStandard})

	// COMMENTS — documentation rules; a category, enabled explicitly (not in any preset).
	r.Register(lint.RuleMeta{Rule: &CommentRecordRule{}, Category: "COMMENTS"})
	r.Register(lint.RuleMeta{Rule: &CommentFieldRule{}, Category: "COMMENTS"})
	r.Register(lint.RuleMeta{Rule: &CommentEnumRule{}, Category: "COMMENTS"})
	r.Register(lint.RuleMeta{Rule: &CommentEnumValueRule{}, Category: "COMMENTS"})
	r.Register(lint.RuleMeta{Rule: &DocMinLengthRule{}, Category: "COMMENTS"})

	// COMPATIBILITY — single-schema evolution hazards. C-02/C-03 are diff-only and
	// live in avrodiff (see compatibility.go).
	r.Register(lint.RuleMeta{Rule: &NoFieldWithoutDefaultRule{}, Category: "COMPATIBILITY"})
	r.Register(lint.RuleMeta{Rule: &EnumDefaultBeforeAddRule{}, Category: "COMPATIBILITY"})

	// CONFLUENT — Confluent Schema Registry conventions. CF-03 is registry-only and
	// out of scope (see confluent.go).
	r.Register(lint.RuleMeta{Rule: &SubjectNamingStrategyRule{}, Category: "CONFLUENT"})
	r.Register(lint.RuleMeta{Rule: &CompatibilityModeSetRule{}, Category: "CONFLUENT"})
}
