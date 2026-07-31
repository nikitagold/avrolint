package lint

import (
	"encoding/json"
	"fmt"
	"os"
)

// Schema is the parsed representation of a single .avsc file.
//
// The Avro grammar's start symbol is Type, not Record: a schema document may have
// any type at its root (record, enum, array, union, primitive, ...). The parser is
// therefore total over valid Avro and always populates RootType. Whether the root
// "should" be a record is a lint policy (rule SINGLE_ROOT_RECORD), not a parse
// concern. See MVP_NOTES.md "Архитектурные решения" for the full rationale.
type Schema struct {
	FilePath string
	RootType FieldType      // the root type, whatever its kind — always populated
	Root     *RecordType    // convenience: == RootType when the root is a record, else nil
	Raw      map[string]any // original JSON when the root is an object, else nil
}

// RecordType represents an Avro record.
type RecordType struct {
	Name      string
	Namespace string
	Doc       string
	Fields    []*Field
	Aliases   []string
}

func (r *RecordType) TypeName() string { return "record" }

// Field is a single field within a record.
type Field struct {
	Name    string
	Type    FieldType
	Doc     string
	Default *any // nil means no default was specified
	Aliases []string
	Order   string
}

// FieldType is implemented by all Avro type nodes in the AST.
type FieldType interface {
	TypeName() string
}

// PrimitiveType covers null, boolean, int, long, float, double, bytes, string.
type PrimitiveType struct {
	Name string
}

func (p *PrimitiveType) TypeName() string { return p.Name }

// UnionType is an Avro union: ["null", "string"].
type UnionType struct {
	Types []FieldType
}

func (u *UnionType) TypeName() string { return "union" }

// EnumType is an Avro enum.
type EnumType struct {
	Name      string
	Namespace string
	Symbols   []string
	Default   string
	Doc       string
	Aliases   []string
}

func (e *EnumType) TypeName() string { return "enum" }

// ArrayType is an Avro array.
type ArrayType struct {
	Items FieldType
}

func (a *ArrayType) TypeName() string { return "array" }

// MapType is an Avro map (string keys, typed values).
type MapType struct {
	Values FieldType
}

func (m *MapType) TypeName() string { return "map" }

// LogicalType wraps a base type with a logicalType annotation.
// e.g. {"type": "bytes", "logicalType": "decimal", "precision": 10, "scale": 2}
type LogicalType struct {
	Base        FieldType
	LogicalName string
	Params      map[string]any
}

func (l *LogicalType) TypeName() string { return "logical:" + l.LogicalName }

// RefType is a reference to a named type defined elsewhere in the schema.
type RefType struct {
	Name string
}

func (r *RefType) TypeName() string { return r.Name }

// FixedType is an Avro fixed-length byte sequence.
type FixedType struct {
	Name      string
	Namespace string
	Size      int
	Aliases   []string
}

func (f *FixedType) TypeName() string { return "fixed" }

// ParseSchema reads and parses an .avsc file from disk.
func ParseSchema(path string) (*Schema, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return ParseSchemaBytes(data, path)
}

// ParseSchemaBytes parses an Avro schema from raw JSON bytes.
// path is used only for error messages.
//
// It accepts any valid top-level Avro type (record, enum, array, map, union,
// logical, primitive, named reference). The root is exposed via Schema.RootType;
// Schema.Root is a convenience alias set only when the root is a record.
func ParseSchemaBytes(data []byte, path string) (*Schema, error) {
	var raw any
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parse %s: invalid JSON: %w", path, err)
	}

	rootType, err := parseFieldType(raw)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}

	schema := &Schema{
		FilePath: path,
		RootType: rootType,
	}
	if record, ok := rootType.(*RecordType); ok {
		schema.Root = record
	}
	if obj, ok := raw.(map[string]any); ok {
		schema.Raw = obj
	}

	return schema, nil
}

func parseRecord(m map[string]any) (*RecordType, error) {
	typ, _ := m["type"].(string)
	if typ != "record" {
		return nil, fmt.Errorf("expected type=record, got %q", typ)
	}

	name, _ := m["name"].(string)
	namespace, _ := m["namespace"].(string)
	doc, _ := m["doc"].(string)

	record := &RecordType{
		Name:      name,
		Namespace: namespace,
		Doc:       doc,
		Aliases:   parseStringSlice(m["aliases"]),
	}

	fieldsRaw, _ := m["fields"].([]any)
	for i, fRaw := range fieldsRaw {
		fMap, ok := fRaw.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("fields[%d] is not an object", i)
		}
		field, err := parseField(fMap)
		if err != nil {
			return nil, fmt.Errorf("fields[%d]: %w", i, err)
		}
		record.Fields = append(record.Fields, field)
	}

	return record, nil
}

func parseField(m map[string]any) (*Field, error) {
	name, _ := m["name"].(string)
	doc, _ := m["doc"].(string)
	order, _ := m["order"].(string)

	typeRaw, ok := m["type"]
	if !ok {
		return nil, fmt.Errorf("field %q: missing type", name)
	}

	fieldType, err := parseFieldType(typeRaw)
	if err != nil {
		return nil, fmt.Errorf("field %q: %w", name, err)
	}

	var defaultVal *any
	if def, exists := m["default"]; exists {
		defaultVal = &def
	}

	return &Field{
		Name:    name,
		Type:    fieldType,
		Doc:     doc,
		Default: defaultVal,
		Aliases: parseStringSlice(m["aliases"]),
		Order:   order,
	}, nil
}

func parseFieldType(v any) (FieldType, error) {
	switch val := v.(type) {
	case string:
		return parsePrimitiveOrRef(val), nil
	case []any:
		return parseUnion(val)
	case map[string]any:
		return parseComplexType(val)
	default:
		return nil, fmt.Errorf("unexpected type value: %T", v)
	}
}

func parsePrimitiveOrRef(name string) FieldType {
	switch name {
	case "null", "boolean", "int", "long", "float", "double", "bytes", "string":
		return &PrimitiveType{Name: name}
	default:
		return &RefType{Name: name}
	}
}

func parseUnion(items []any) (*UnionType, error) {
	union := &UnionType{}
	for i, item := range items {
		ft, err := parseFieldType(item)
		if err != nil {
			return nil, fmt.Errorf("union[%d]: %w", i, err)
		}
		union.Types = append(union.Types, ft)
	}
	return union, nil
}

func parseComplexType(m map[string]any) (FieldType, error) {
	// Logical types: {"type": "bytes", "logicalType": "decimal", ...}
	if logicalName, ok := m["logicalType"].(string); ok {
		baseRaw, ok := m["type"]
		if !ok {
			return nil, fmt.Errorf("logical type %q missing base type", logicalName)
		}
		base, err := parseFieldType(baseRaw)
		if err != nil {
			return nil, fmt.Errorf("logical type %q base: %w", logicalName, err)
		}
		params := make(map[string]any, len(m))
		for k, v := range m {
			if k != "type" && k != "logicalType" {
				params[k] = v
			}
		}
		return &LogicalType{Base: base, LogicalName: logicalName, Params: params}, nil
	}

	typ, _ := m["type"].(string)
	switch typ {
	case "record":
		return parseRecord(m)
	case "enum":
		return parseEnum(m)
	case "array":
		itemsRaw, ok := m["items"]
		if !ok {
			return nil, fmt.Errorf("array missing items")
		}
		items, err := parseFieldType(itemsRaw)
		if err != nil {
			return nil, fmt.Errorf("array items: %w", err)
		}
		return &ArrayType{Items: items}, nil
	case "map":
		valuesRaw, ok := m["values"]
		if !ok {
			return nil, fmt.Errorf("map missing values")
		}
		values, err := parseFieldType(valuesRaw)
		if err != nil {
			return nil, fmt.Errorf("map values: %w", err)
		}
		return &MapType{Values: values}, nil
	case "null", "boolean", "int", "long", "float", "double", "bytes", "string":
		return &PrimitiveType{Name: typ}, nil
	case "fixed":
		return parseFixed(m)
	default:
		return nil, fmt.Errorf("unknown complex type %q", typ)
	}
}

func parseEnum(m map[string]any) (*EnumType, error) {
	name, _ := m["name"].(string)
	namespace, _ := m["namespace"].(string)
	doc, _ := m["doc"].(string)
	defaultVal, _ := m["default"].(string)

	return &EnumType{
		Name:      name,
		Namespace: namespace,
		Symbols:   parseStringSlice(m["symbols"]),
		Default:   defaultVal,
		Doc:       doc,
		Aliases:   parseStringSlice(m["aliases"]),
	}, nil
}

func parseFixed(m map[string]any) (*FixedType, error) {
	name, _ := m["name"].(string)
	namespace, _ := m["namespace"].(string)
	var size int
	if sizeRaw, ok := m["size"]; ok {
		if v, ok := sizeRaw.(float64); ok {
			size = int(v)
		}
	}
	return &FixedType{
		Name:      name,
		Namespace: namespace,
		Size:      size,
		Aliases:   parseStringSlice(m["aliases"]),
	}, nil
}

func parseStringSlice(v any) []string {
	raw, ok := v.([]any)
	if !ok {
		return nil
	}
	result := make([]string, 0, len(raw))
	for _, item := range raw {
		if s, ok := item.(string); ok {
			result = append(result, s)
		}
	}
	return result
}
