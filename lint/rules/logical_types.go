package rules

import (
	"strings"

	"github.com/nikitagold/avrolint/lint"
)

// decimalLogicalName is the Avro logicalType annotation for fixed-point decimals.
const decimalLogicalName = "decimal"

// hasParam reports whether a logical type carries a non-nil parameter for key.
func hasParam(l *lint.LogicalType, key string) bool {
	if l.Params == nil {
		return false
	}
	v, ok := l.Params[key]
	return ok && v != nil
}

// DecimalRequirePrecisionRule (LT-01) requires decimals to declare precision.
// A decimal without precision is invalid per the Avro spec and produces undefined
// encoding behaviour.
type DecimalRequirePrecisionRule struct{}

func (r *DecimalRequirePrecisionRule) ID() string { return "DECIMAL_REQUIRE_PRECISION" }

func (r *DecimalRequirePrecisionRule) Description() string {
	return "A decimal logical type must declare precision."
}

func (r *DecimalRequirePrecisionRule) Check(schema *lint.Schema, _ lint.RuleConfig) []lint.Violation {
	var out []lint.Violation
	walkLogicalTypes(schema.RootType, func(l *lint.LogicalType, path string) {
		if l.LogicalName != decimalLogicalName || hasParam(l, "precision") {
			return
		}
		out = append(out, lint.Violation{
			RuleID:  "LT-01",
			Path:    rootPath(path),
			Message: "decimal logical type has no precision",
		})
	})
	return out
}

// DecimalRequireScaleRule (LT-02) requires decimals to declare scale. While Avro
// defaults scale to 0, relying on the implicit default is error-prone for monetary
// values, so the linter requires it to be explicit.
type DecimalRequireScaleRule struct{}

func (r *DecimalRequireScaleRule) ID() string { return "DECIMAL_REQUIRE_SCALE" }

func (r *DecimalRequireScaleRule) Description() string {
	return "A decimal logical type must declare scale."
}

func (r *DecimalRequireScaleRule) Check(schema *lint.Schema, _ lint.RuleConfig) []lint.Violation {
	var out []lint.Violation
	walkLogicalTypes(schema.RootType, func(l *lint.LogicalType, path string) {
		if l.LogicalName != decimalLogicalName || hasParam(l, "scale") {
			return
		}
		out = append(out, lint.Violation{
			RuleID:  "LT-02",
			Path:    rootPath(path),
			Message: "decimal logical type has no scale",
		})
	})
	return out
}

// temporalPrecision returns the precision suffix ("millis"/"micros") of a temporal
// logical type (time, timestamp, local-timestamp) and whether name is temporal.
func temporalPrecision(name string) (string, bool) {
	for _, suf := range []string{"-millis", "-micros"} {
		if !strings.HasSuffix(name, suf) {
			continue
		}
		switch strings.TrimSuffix(name, suf) {
		case "time", "timestamp", "local-timestamp":
			return strings.TrimPrefix(suf, "-"), true
		}
	}
	return "", false
}

// TimestampPrecisionRule (LT-03) requires temporal logical types to use a single
// preferred precision (millis by default; configurable via "preferred"), so a
// schema does not mix millis and micros across fields.
type TimestampPrecisionRule struct{}

func (r *TimestampPrecisionRule) ID() string { return "TIMESTAMP_PRECISION" }

func (r *TimestampPrecisionRule) Description() string {
	return "Temporal logical types must use the preferred precision (default millis)."
}

func (r *TimestampPrecisionRule) Check(schema *lint.Schema, cfg lint.RuleConfig) []lint.Violation {
	preferred := cfg.GetString("preferred", "millis")
	var out []lint.Violation
	walkLogicalTypes(schema.RootType, func(l *lint.LogicalType, path string) {
		prec, ok := temporalPrecision(l.LogicalName)
		if !ok || prec == preferred {
			return
		}
		out = append(out, lint.Violation{
			RuleID:  "LT-03",
			Path:    rootPath(path),
			Message: "temporal type " + quote(l.LogicalName) + " should use precision " + quote(preferred),
		})
	})
	return out
}

// UUIDUseStringLogicalTypeRule (LT-04) flags UUID-looking fields typed as a bare
// string: a UUID should be a string with logicalType:uuid so it is validated and
// self-describing. Name-based heuristic.
type UUIDUseStringLogicalTypeRule struct{}

func (r *UUIDUseStringLogicalTypeRule) ID() string { return "UUID_USE_STRING_LOGICAL_TYPE" }

func (r *UUIDUseStringLogicalTypeRule) Description() string {
	return "UUID fields must use string with logicalType:uuid, not a bare string."
}

func (r *UUIDUseStringLogicalTypeRule) Check(schema *lint.Schema, _ lint.RuleConfig) []lint.Violation {
	var out []lint.Violation
	walkFields(schema.RootType, func(_ *lint.RecordType, field *lint.Field, path string) {
		if !looksLikeUUIDField(field.Name) || !hasBarePrimitive(field.Type, "string") {
			return
		}
		out = append(out, lint.Violation{
			RuleID:  "LT-04",
			Path:    path,
			Message: "UUID field " + quote(field.Name) + " uses a bare string; use logicalType:uuid",
		})
	})
	return out
}
