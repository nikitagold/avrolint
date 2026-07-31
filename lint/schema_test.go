package lint

import (
	"testing"
)

func TestParseSchemaBytes_BasicRecord(t *testing.T) {
	src := `{
		"type": "record",
		"name": "PaymentEvent",
		"namespace": "com.example.payments",
		"doc": "A payment event",
		"fields": [
			{"name": "id",     "type": "string", "doc": "event id"},
			{"name": "amount", "type": {"type": "bytes", "logicalType": "decimal", "precision": 10, "scale": 2}},
			{"name": "status", "type": {"type": "enum", "name": "Status", "symbols": ["PENDING", "DONE"], "default": "PENDING"}},
			{"name": "tags",   "type": {"type": "array", "items": "string"}},
			{"name": "meta",   "type": {"type": "map",   "values": "string"}},
			{"name": "note",   "type": ["null", "string"], "default": null}
		]
	}`

	schema, err := ParseSchemaBytes([]byte(src), "test.avsc")
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}

	if schema.Root.Name != "PaymentEvent" {
		t.Errorf("root name: got %q, want %q", schema.Root.Name, "PaymentEvent")
	}
	if schema.Root.Namespace != "com.example.payments" {
		t.Errorf("namespace: got %q", schema.Root.Namespace)
	}
	if len(schema.Root.Fields) != 6 {
		t.Fatalf("fields: got %d, want 6", len(schema.Root.Fields))
	}

	// id — primitive string
	if schema.Root.Fields[0].Type.TypeName() != "string" {
		t.Errorf("fields[0] type: got %q, want string", schema.Root.Fields[0].Type.TypeName())
	}

	// amount — logical decimal
	lt, ok := schema.Root.Fields[1].Type.(*LogicalType)
	if !ok {
		t.Fatalf("fields[1] type: expected *LogicalType, got %T", schema.Root.Fields[1].Type)
	}
	if lt.LogicalName != "decimal" {
		t.Errorf("logical name: got %q, want decimal", lt.LogicalName)
	}

	// status — enum
	et, ok := schema.Root.Fields[2].Type.(*EnumType)
	if !ok {
		t.Fatalf("fields[2] type: expected *EnumType, got %T", schema.Root.Fields[2].Type)
	}
	if et.Name != "Status" {
		t.Errorf("enum name: got %q", et.Name)
	}
	if len(et.Symbols) != 2 {
		t.Errorf("enum symbols: got %d, want 2", len(et.Symbols))
	}

	// tags — array
	if _, ok := schema.Root.Fields[3].Type.(*ArrayType); !ok {
		t.Errorf("fields[3] type: expected *ArrayType, got %T", schema.Root.Fields[3].Type)
	}

	// meta — map
	if _, ok := schema.Root.Fields[4].Type.(*MapType); !ok {
		t.Errorf("fields[4] type: expected *MapType, got %T", schema.Root.Fields[4].Type)
	}

	// note — union ["null", "string"] with default
	ut, ok := schema.Root.Fields[5].Type.(*UnionType)
	if !ok {
		t.Fatalf("fields[5] type: expected *UnionType, got %T", schema.Root.Fields[5].Type)
	}
	if len(ut.Types) != 2 {
		t.Errorf("union types: got %d, want 2", len(ut.Types))
	}
	if schema.Root.Fields[5].Default == nil {
		t.Error("fields[5] default: expected non-nil")
	}
}

func TestParseSchemaBytes_NestedRecord(t *testing.T) {
	src := `{
		"type": "record",
		"name": "Order",
		"namespace": "com.example",
		"fields": [
			{
				"name": "address",
				"type": {
					"type": "record",
					"name": "Address",
					"fields": [
						{"name": "street", "type": "string"}
					]
				}
			}
		]
	}`

	schema, err := ParseSchemaBytes([]byte(src), "test.avsc")
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}

	nested, ok := schema.Root.Fields[0].Type.(*RecordType)
	if !ok {
		t.Fatalf("fields[0] type: expected *RecordType, got %T", schema.Root.Fields[0].Type)
	}
	if nested.Name != "Address" {
		t.Errorf("nested record name: got %q, want Address", nested.Name)
	}
}

func TestParseSchemaBytes_InvalidJSON(t *testing.T) {
	_, err := ParseSchemaBytes([]byte(`{invalid`), "bad.avsc")
	if err == nil {
		t.Error("expected parse error for invalid JSON")
	}
}

// --- Total parser: non-record roots --------------------------------------
// The Avro grammar's start symbol is Type, not Record, so the parser accepts any
// top-level type. "Root must be a record" is enforced by a lint rule, not here.

func TestParseSchemaBytes_TopLevelEnum_ParsesWithNilRoot(t *testing.T) {
	s, err := ParseSchemaBytes([]byte(`{"type":"enum","name":"Color","symbols":["RED","GREEN"]}`), "enum.avsc")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Root != nil {
		t.Errorf("Root should be nil for non-record root, got %v", s.Root)
	}
	en, ok := s.RootType.(*EnumType)
	if !ok {
		t.Fatalf("RootType: expected *EnumType, got %T", s.RootType)
	}
	if en.Name != "Color" || len(en.Symbols) != 2 {
		t.Errorf("enum parsed wrong: %+v", en)
	}
}

func TestParseSchemaBytes_TopLevelUnion_ParsesWithNilRootAndRaw(t *testing.T) {
	s, err := ParseSchemaBytes([]byte(`["null","string"]`), "union.avsc")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Root != nil {
		t.Errorf("Root should be nil for union root, got %v", s.Root)
	}
	if s.Raw != nil {
		t.Errorf("Raw should be nil for non-object root, got %v", s.Raw)
	}
	ut, ok := s.RootType.(*UnionType)
	if !ok {
		t.Fatalf("RootType: expected *UnionType, got %T", s.RootType)
	}
	if len(ut.Types) != 2 || ut.Types[0].TypeName() != "null" {
		t.Errorf("union parsed wrong: %+v", ut)
	}
}

func TestParseSchemaBytes_TopLevelArray_ParsesWithNilRoot(t *testing.T) {
	s, err := ParseSchemaBytes([]byte(`{"type":"array","items":"string"}`), "array.avsc")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, ok := s.RootType.(*ArrayType); !ok {
		t.Fatalf("RootType: expected *ArrayType, got %T", s.RootType)
	}
	if s.Root != nil {
		t.Errorf("Root should be nil for array root, got %v", s.Root)
	}
}

func TestParseSchemaBytes_RecordRoot_SetsBothRootAndRootType(t *testing.T) {
	s := mustParseSchema(t, `{"type":"record","name":"Foo","fields":[]}`)
	if s.Root == nil {
		t.Fatal("Root should be set for a record root")
	}
	if r, ok := s.RootType.(*RecordType); !ok || r != s.Root {
		t.Errorf("RootType and Root should be the same record, got RootType=%T", s.RootType)
	}
}

// --- Default and nil semantics -------------------------------------------
//
// These tests document the exact difference between "field has no default"
// and "field has default: null". Several rules (e.g. FL-01) depend on this.

func TestParseSchemaBytes_FieldWithNoDefault_HasNilPointer(t *testing.T) {
	// A field that does not declare "default" at all must have Default == nil.
	// Rules use this to distinguish "default omitted" from "default is null".
	s := mustParseSchema(t, `{"type":"record","name":"Foo","fields":[
		{"name":"x","type":"string"}
	]}`)

	if s.Root.Fields[0].Default != nil {
		t.Error("field with no default key must have Default == nil")
	}
}

func TestParseSchemaBytes_FieldWithExplicitNullDefault_HasNonNilPointer(t *testing.T) {
	// "default": null is a valid Avro default (required for nullable unions).
	// Default must be a non-nil pointer even though the pointed-to value is nil.
	s := mustParseSchema(t, `{"type":"record","name":"Foo","fields":[
		{"name":"x","type":["null","string"],"default":null}
	]}`)

	if s.Root.Fields[0].Default == nil {
		t.Error(`field with "default": null must have a non-nil Default pointer`)
	}
}

// --- Aliases -------------------------------------------------------------

func TestParseSchemaBytes_AliasesOnRecordAndField(t *testing.T) {
	// Aliases are used by avrodiff and by the ALIASES_ON_RENAME rule.
	// They must be parsed on both records and individual fields.
	s := mustParseSchema(t, `{
		"type": "record",
		"name": "NewName",
		"aliases": ["OldName"],
		"fields": [
			{"name": "newField", "type": "string", "aliases": ["oldField"]}
		]
	}`)

	if len(s.Root.Aliases) != 1 || s.Root.Aliases[0] != "OldName" {
		t.Errorf("record aliases: got %v, want [OldName]", s.Root.Aliases)
	}
	if len(s.Root.Fields[0].Aliases) != 1 || s.Root.Fields[0].Aliases[0] != "oldField" {
		t.Errorf("field aliases: got %v, want [oldField]", s.Root.Fields[0].Aliases)
	}
}

// --- Type references -----------------------------------------------------

func TestParseSchemaBytes_NamedTypeReference_ParsesAsRefType(t *testing.T) {
	// A field whose type is a string like "com.example.Address" (not a primitive)
	// must parse as a RefType, not a PrimitiveType.
	s := mustParseSchema(t, `{"type":"record","name":"Order","fields":[
		{"name":"address","type":"com.example.Address"}
	]}`)

	ref, ok := s.Root.Fields[0].Type.(*RefType)
	if !ok {
		t.Fatalf("named type reference must parse as *RefType, got %T", s.Root.Fields[0].Type)
	}
	if ref.Name != "com.example.Address" {
		t.Errorf("ref name: got %q, want %q", ref.Name, "com.example.Address")
	}
}

// --- Primitive object form and fixed type --------------------------------

func TestParseSchemaBytes_PrimitiveObjectForm_ParsesAsPrimitiveType(t *testing.T) {
	// {"type": "string"} is valid Avro and must parse as *PrimitiveType, not error.
	s := mustParseSchema(t, `{"type":"record","name":"Foo","fields":[
		{"name":"x","type":{"type":"string"}}
	]}`)

	pt, ok := s.Root.Fields[0].Type.(*PrimitiveType)
	if !ok {
		t.Fatalf("primitive object form: expected *PrimitiveType, got %T", s.Root.Fields[0].Type)
	}
	if pt.Name != "string" {
		t.Errorf("primitive name: got %q, want string", pt.Name)
	}
}

func TestParseSchemaBytes_FixedType_ParsesAsFixedType(t *testing.T) {
	// {"type":"fixed","name":"md5","size":16} must parse as *FixedType.
	s := mustParseSchema(t, `{"type":"record","name":"Foo","fields":[
		{"name":"hash","type":{"type":"fixed","name":"md5","size":16}}
	]}`)

	ft, ok := s.Root.Fields[0].Type.(*FixedType)
	if !ok {
		t.Fatalf("fixed type: expected *FixedType, got %T", s.Root.Fields[0].Type)
	}
	if ft.Name != "md5" {
		t.Errorf("fixed name: got %q, want md5", ft.Name)
	}
	if ft.Size != 16 {
		t.Errorf("fixed size: got %d, want 16", ft.Size)
	}
}

func TestParseSchemaBytes_TopLevelFixed_ParsesWithNilRoot(t *testing.T) {
	s, err := ParseSchemaBytes([]byte(`{"type":"fixed","name":"Checksum","namespace":"com.example","size":4}`), "fixed.avsc")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	ft, ok := s.RootType.(*FixedType)
	if !ok {
		t.Fatalf("RootType: expected *FixedType, got %T", s.RootType)
	}
	if ft.Name != "Checksum" || ft.Size != 4 {
		t.Errorf("fixed parsed wrong: %+v", ft)
	}
	if s.Root != nil {
		t.Error("Root should be nil for fixed root")
	}
}

// --- Error cases ---------------------------------------------------------

func TestParseSchemaBytes_FieldMissingType_ReturnsError(t *testing.T) {
	_, err := ParseSchemaBytes([]byte(`{"type":"record","name":"Foo","fields":[
		{"name":"x"}
	]}`), "bad.avsc")
	if err == nil {
		t.Error("field without type must cause a parse error")
	}
}

// mustParseSchema is a test helper for use in rule tests.
func mustParseSchema(t *testing.T, src string) *Schema {
	t.Helper()
	s, err := ParseSchemaBytes([]byte(src), "<test>")
	if err != nil {
		t.Fatalf("mustParseSchema: %v", err)
	}
	return s
}
