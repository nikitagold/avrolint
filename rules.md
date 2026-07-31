# avrolint rules

Reference for every rule `avrolint` implements, with examples. See
[README.md](README.md) for installation, the `avro.yaml` config format, presets,
and severity.

## How to read this

- Each rule has a **constant name** (e.g. `FIELD_NAMING_CONVENTION`) used in config,
  and a **short code** (e.g. `N-02`) shown in output.
- **Presets** are nested: `MINIMAL` ⊂ `BASIC` ⊂ `STANDARD`. **Categories**
  (`COMMENTS`, `COMPATIBILITY`, `CONFLUENT`) are opt-in and never included by a
  preset.
- Severity is set per rule in config (`error` by default); it is not part of the
  rule itself.
- All rules are read-only and analyse a single schema. Rules that need to compare
  two schema versions live in [`avrodiff`](../avrodiff) — see
  [Out of scope](#out-of-scope) below.

37 rules: 6 MINIMAL + 9 BASIC + 13 STANDARD + 5 COMMENTS + 2 COMPATIBILITY +
2 CONFLUENT.

### Naming styles

The `N-0x` rules accept a `style` parameter:

| Style | Example |
|---|---|
| `PascalCase` | `MyRecord` |
| `camelCase` | `myField` |
| `snake_case` | `my_field` |
| `UPPER_SNAKE_CASE` | `MY_FIELD` |

---

## MINIMAL

Violations here cause runtime errors or broken compatibility.

### `REQUIRE_NAMESPACE` — S-01

The root record must declare a non-empty namespace (explicit, or as a dotted prefix
of the name). Without one, schemas collide in a registry and don't scale across
teams.

**Bad**

```json
{"type": "record", "name": "PaymentEvent", "fields": []}
```

**Good**

```json
{"type": "record", "name": "PaymentEvent", "namespace": "com.acme.payments", "fields": []}
```

### `REQUIRE_DEFAULT_FOR_NULLABLE` — FL-01

A nullable field (a union containing `null`) must declare a `default`. `default: null`
counts — what's flagged is the *absence* of a default.

**Bad**

```json
{"name": "note", "type": ["null", "string"]}
```

**Good**

```json
{"name": "note", "type": ["null", "string"], "default": null}
```

### `NULL_FIRST_IN_UNION` — FL-02

In a nullable union, `null` must be the first branch (Avro requires the default to
match the first branch's type).

**Bad**

```json
{"name": "note", "type": ["string", "null"]}
```

**Good**

```json
{"name": "note", "type": ["null", "string"], "default": null}
```

### `ENUM_REQUIRE_DEFAULT` — EN-01

Every enum must declare a `default` symbol, so unknown values from newer producers
decode to it instead of failing.

**Bad**

```json
{"type": "enum", "name": "Status", "symbols": ["NEW", "DONE"]}
```

**Good**

```json
{"type": "enum", "name": "Status", "symbols": ["NEW", "DONE"], "default": "NEW"}
```

### `DECIMAL_REQUIRE_PRECISION` — LT-01

A `decimal` logical type must declare `precision`. A decimal without it is invalid
per the Avro spec.

**Bad**

```json
{"type": "bytes", "logicalType": "decimal", "scale": 2}
```

**Good**

```json
{"type": "bytes", "logicalType": "decimal", "precision": 10, "scale": 2}
```

### `DECIMAL_REQUIRE_SCALE` — LT-02

A `decimal` logical type must declare `scale` explicitly (relying on the implicit
default of 0 is error-prone for monetary values).

**Bad**

```json
{"type": "bytes", "logicalType": "decimal", "precision": 10}
```

**Good**

```json
{"type": "bytes", "logicalType": "decimal", "precision": 10, "scale": 2}
```

---

## BASIC

`MINIMAL` plus naming and structure conventions.

### `RECORD_NAMING_CONVENTION` — N-01

Record names must match the configured `style` (default `PascalCase`).

**Bad** — `{"type": "record", "name": "payment_event", ...}`
**Good** — `{"type": "record", "name": "PaymentEvent", ...}`

```yaml
lint:
  rules:
    RECORD_NAMING_CONVENTION:
      style: PascalCase
```

### `FIELD_NAMING_CONVENTION` — N-02

Field names must match the configured `style` (default `camelCase`).

**Bad** — `{"name": "user_id", "type": "string"}`
**Good** — `{"name": "userId", "type": "string"}`

### `ENUM_NAMING_CONVENTION` — N-03

Enum names must match the configured `style` (default `PascalCase`).

**Bad** — `{"type": "enum", "name": "orderStatus", ...}`
**Good** — `{"type": "enum", "name": "OrderStatus", ...}`

### `ENUM_VALUE_NAMING_CONVENTION` — N-04

Enum symbols must match the configured `style` (default `UPPER_SNAKE_CASE`). Reported
once per offending symbol.

**Bad** — `"symbols": ["new", "inProgress"]`
**Good** — `"symbols": ["NEW", "IN_PROGRESS"]`

### `NAMESPACE_LOWERCASE` — N-05

Namespaces must contain no uppercase letters.

**Bad** — `"namespace": "com.Acme.Payments"`
**Good** — `"namespace": "com.acme.payments"`

### `SINGLE_ROOT_RECORD` — S-02

The schema root must be a single record (not a union, array, enum, or primitive).
The parser accepts any top-level Avro type; this rule enforces that it's a record.

**Bad**

```json
["null", "string"]
```

**Good**

```json
{"type": "record", "name": "Foo", "fields": [{"name": "x", "type": "string"}]}
```

### `NO_EMPTY_RECORD` — S-03

Every record must declare at least one field.

**Bad** — `{"type": "record", "name": "Foo", "fields": []}`
**Good** — `{"type": "record", "name": "Foo", "fields": [{"name": "x", "type": "string"}]}`

### `NO_FIELD_NAMED_TYPE` — FL-03

A field must not be named `type` — it collides with the Avro schema keyword in many
tools and serializers.

**Bad** — `{"name": "type", "type": "string"}`
**Good** — `{"name": "kind", "type": "string"}`

### `NO_RECURSIVE_TYPES` — FL-04

Records must not form a reference cycle (`record → … → record`). Recursive schemas
can't be represented in many downstream systems (columnar stores, SQL projections).

**Bad** — a self-referential record:

```json
{"type": "record", "name": "Node", "fields": [
  {"name": "next", "type": ["null", "Node"], "default": null}
]}
```

**Good** — a bounded, non-recursive shape (e.g. a list of leaf records).

---

## STANDARD

`BASIC` plus design and evolution best practices.

### `NAMESPACE_REVERSE_DOMAIN` — N-06

Namespaces must use reverse-domain notation: at least two dot-separated identifier
segments.

**Bad** — `"namespace": "payments"`
**Good** — `"namespace": "com.acme.payments"`

### `FILE_MATCH_RECORD_NAME` — N-07

The `.avsc` file name must match the root record's (simple) name.

**Bad** — record `PaymentEvent` in `event.avsc`
**Good** — record `PaymentEvent` in `PaymentEvent.avsc`

### `NO_INLINE_COMPLEX_TYPES` — S-04

Nested records and enums must be defined as named types and referenced by name,
not defined inline within a field.

**Bad**

```json
{"type": "record", "name": "Order", "fields": [
  {"name": "status", "type": {"type": "enum", "name": "Status", "symbols": ["NEW"], "default": "NEW"}}
]}
```

**Good** — define `Status` as its own named type and reference it:

```json
{"name": "status", "type": "com.acme.Status"}
```

### `REQUIRE_VERSION` — S-05

The root record must carry a string `version` field.

**Bad** — no `version` field.
**Good**

```json
{"name": "version", "type": "string", "default": "1.0.0"}
```

### `VERSION_SEMVER_FORMAT` — S-06

When the `version` field has a string default, it must be a semantic version
(`MAJOR.MINOR.PATCH`). Validated only when a default is present, so it composes with
`REQUIRE_VERSION`.

**Bad** — `{"name": "version", "type": "string", "default": "v1"}`
**Good** — `{"name": "version", "type": "string", "default": "1.0.0"}`

### `NO_BARE_BYTES` — FL-05

`bytes` must carry a `logicalType` (e.g. `decimal`) so its meaning is explicit.

**Bad** — `{"name": "amount", "type": "bytes"}`
**Good** — `{"name": "amount", "type": {"type": "bytes", "logicalType": "decimal", "precision": 10, "scale": 2}}`

### `NO_BARE_INT_FOR_DATES` — FL-06

Date/time-looking fields (name contains `date`/`time`, or ends in `At`/`_at`) must
use a temporal `logicalType`, not a bare `int`/`long`. *Name-based heuristic.*

**Bad** — `{"name": "createdAt", "type": "long"}`
**Good** — `{"name": "createdAt", "type": {"type": "long", "logicalType": "timestamp-millis"}}`

### `FIELDS_HAVE_DEFAULT` — FL-07

Every field must declare a `default`. Stricter than `REQUIRE_DEFAULT_FOR_NULLABLE`
(which only covers nullable fields).

**Bad** — `{"name": "x", "type": "string"}`
**Good** — `{"name": "x", "type": "string", "default": ""}`

### `ENUM_DEFAULT_IS_UNKNOWN` — EN-02

An enum's default must be a catch-all sentinel. Configurable via `allowed_values`
(default `[UNKNOWN, UNSPECIFIED]`).

**Bad** — `"symbols": ["NEW", "DONE"], "default": "NEW"`
**Good** — `"symbols": ["UNKNOWN", "NEW", "DONE"], "default": "UNKNOWN"`

```yaml
lint:
  rules:
    ENUM_DEFAULT_IS_UNKNOWN:
      allowed_values: [UNKNOWN, NONE]
```

### `ENUM_VALUE_PREFIX` — EN-03

Enum symbols must be prefixed with the enum name in UPPER_SNAKE_CASE
(`OrderStatus` → `ORDER_STATUS_`). Reported once per offending symbol.

**Bad** — enum `OrderStatus` with `"symbols": ["NEW", "DONE"]`
**Good** — `"symbols": ["ORDER_STATUS_NEW", "ORDER_STATUS_DONE"]`

> Note: this can conflict with `ENUM_DEFAULT_IS_UNKNOWN` (a bare `UNKNOWN` lacks the
> prefix). Enabling both means symbols like `ORDER_STATUS_UNKNOWN`.

### `NO_SINGLE_VALUE_ENUM` — EN-04

An enum must have more than one symbol — a one-value enum carries no information.

**Bad** — `"symbols": ["ONLY"]`
**Good** — `"symbols": ["NEW", "DONE"]`

### `TIMESTAMP_PRECISION` — LT-03

Temporal logical types (`time`, `timestamp`, `local-timestamp`) must use a single
preferred precision. Configurable via `preferred` (default `millis`).

**Bad** (default `millis`) — `{"type": "long", "logicalType": "timestamp-micros"}`
**Good** — `{"type": "long", "logicalType": "timestamp-millis"}`

```yaml
lint:
  rules:
    TIMESTAMP_PRECISION:
      preferred: micros
```

### `UUID_USE_STRING_LOGICAL_TYPE` — LT-04

UUID-looking fields (name contains `uuid`/`guid`) must use a string with
`logicalType: uuid`, not a bare string. *Name-based heuristic.*

**Bad** — `{"name": "userUuid", "type": "string"}`
**Good** — `{"name": "userUuid", "type": {"type": "string", "logicalType": "uuid"}}`

---

## COMMENTS (category)

Mandatory documentation. Opt-in: enable with `presets: [..., COMMENTS]` or
`--preset COMMENTS`.

### `COMMENT_RECORD` — D-01

The root record must have a non-empty `doc`.

**Bad** — `{"type": "record", "name": "Foo", "fields": [...]}`
**Good** — `{"type": "record", "name": "Foo", "doc": "A payment event.", "fields": [...]}`

### `COMMENT_FIELD` — D-02

Every field must have a non-empty `doc`.

**Bad** — `{"name": "x", "type": "string"}`
**Good** — `{"name": "x", "type": "string", "doc": "The X value."}`

### `COMMENT_ENUM` — D-03

Every enum must have a non-empty `doc`.

**Bad** — `{"type": "enum", "name": "Status", "symbols": [...]}`
**Good** — `{"type": "enum", "name": "Status", "doc": "Order status.", "symbols": [...]}`

### `COMMENT_ENUM_VALUE` — D-04

Each enum symbol must be mentioned in the enum's `doc` (Avro has no per-symbol doc).
Enums with an empty doc are left to `COMMENT_ENUM`.

**Bad** — `"doc": "NEW means new", "symbols": ["NEW", "DONE"]` (DONE not documented)
**Good** — `"doc": "NEW means new, DONE means finished", "symbols": ["NEW", "DONE"]`

### `DOC_MIN_LENGTH` — D-05

Every present `doc` must be at least `min_length` characters (default 10), to
discourage placeholders. Empty docs are left to the `COMMENT_*` presence rules.

**Bad** — `"doc": "id"`
**Good** — `"doc": "The unique identifier."`

```yaml
lint:
  rules:
    DOC_MIN_LENGTH:
      min_length: 20
```

---

## COMPATIBILITY (category)

Single-schema evolution hazards. Opt-in.

### `NO_FIELD_WITHOUT_DEFAULT` — C-01

Every field must have a default, to preserve forward compatibility. (Mechanically
the same check as `FIELDS_HAVE_DEFAULT`/FL-07, kept separate so the category is
self-contained without a preset.)

**Bad** — `{"name": "x", "type": "string"}`
**Good** — `{"name": "x", "type": "string", "default": ""}`

### `ENUM_DEFAULT_BEFORE_ADD` — C-04

Every enum must have a default so symbols can be added later without breaking old
readers. (Same check as `ENUM_REQUIRE_DEFAULT`/EN-01.)

**Bad** — `{"type": "enum", "name": "Status", "symbols": ["NEW"]}`
**Good** — `{"type": "enum", "name": "Status", "symbols": ["NEW"], "default": "NEW"}`

---

## CONFLUENT (category)

Confluent Schema Registry conventions. Opt-in.

### `SUBJECT_NAMING_STRATEGY` — CF-01

Checks the schema can satisfy the configured `strategy`:

- `topic` (default): the subject derives from an external topic name — nothing in
  the schema to validate (no-op).
- `record` / `topic_record`: the subject embeds the fully-qualified record name, so
  the root record must declare a namespace.

**Bad** (`strategy: record`) — `{"type": "record", "name": "Foo", "fields": [...]}`
**Good** — `{"type": "record", "name": "Foo", "namespace": "com.acme", "fields": [...]}`

```yaml
lint:
  rules:
    SUBJECT_NAMING_STRATEGY:
      strategy: record
```

### `COMPATIBILITY_MODE_SET` — CF-02

The schema must declare its registry compatibility mode explicitly via a top-level
`compatibility` property. Plain Avro doesn't define this — it's a team convention to
keep the intended mode next to the schema.

**Bad** — `{"type": "record", "name": "Foo", "fields": [...]}`
**Good** — `{"type": "record", "name": "Foo", "compatibility": "BACKWARD", "fields": [...]}`
