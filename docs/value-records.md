# Structural value records

Value records connect checked Kinmokusei object types/literals to KIR and both
native Go/C++ outputs. Transparent value aliases, including generic aliases, can name props without
introducing nominal identity. Ordinary functions and capture-free const arrows
accept and return these records. See [the executable component-style example](function-components.md).

```ts
alias Props = { value: int64, enabled: boolean };
alias Nested = { child: Props, rows: [2]int64 };

function update(data: Nested): Nested {
  data.child.value += 3;
  data.child.enabled = true;
  data.rows = [data.rows[1], data.rows[0]];
  return data;
}
```

The argument and return use value semantics: `update(original)` cannot change
`original`. Fields may contain the nine runtime scalar types, fixed arrays,
further structural records, and capture-free function values. Empty records are supported. No owning pointer,
class identity, shared capture or manually released resource is introduced.

## Representation and evaluation

`RecordType` serializes a canonical sorted list of field names/types into a
`record:` type descriptor. `RecordInfo` rejects malformed/noncanonical layouts,
duplicate or invalid field names, and unsupported leaves. Checked frontend
aliases resolve by declaration identity; source field keys survive the
frontend's separate exported-Go-name metadata. No source text is reparsed.

- `record-new`: `Fields` names correspond to `Arguments` in evaluation order.
  Every field must appear exactly once and have the required value type.
- `record-field`: `Name` selects one field of the single record operand.
- `record-set`: statement `Name` identifies an in-scope record binding;
  `Fields` is a nonempty outermost-first field path. `Type` is the root record
  type and `Value` supplies the selected field's new value.

Construction evaluates initializers once in their recorded order, independent
of sorted storage layout. Go uses a typed anonymous value struct; C++ emits
dependency-ordered, digest-named native structs. Private field slots avoid
source/target keyword collisions. The constructors use local value staging,
not heap-backed frames or runtime reflection. Record copies, field replacement
and returns retain native value semantics.

Scalar field compound updates reuse checked fixed-width arithmetic. The source
connection admits identifier-rooted member chains; their target selection has
no calls, dereferences or index effects to duplicate. Ordinary C++ field stores
do not rebuild the whole record. Mixed field/index paths now use the dedicated
[value-path representation](value-paths.md), which stages selector/RHS effects
once and retains checked native references rather than copied containers.

All expression traversal, ownership checks, effect discovery, executable-symbol
remapping and serialization include record operands through the shared
`Arguments` traversal. Record stores validate their RHS ownership/effects.
Stateful sibling calls are staged when needed; a constructor already sequences
its own initializers. Managed leaves remain rejected even when hidden in arrays.

## Boundaries

- Source reads compose with array indexing and returned temporaries. Writes
  accept identifier-rooted paths such as `data.child.value`, `rows[i].value`
  and `data.rows[i]`, including scalar updates and whole-record/array replacement.
  Pointer-based targets and writes through returned temporaries remain rejected.
- Callback-free KIR records support recursive zero initialization and value equality; the current
  frontend rejects object equality and uninitialized source declarations.
  These are backend capabilities, not connected source features.
- Function-bearing KIR records support nil initialization and reject equality,
  recursively through their fields and array elements. Callback selection is
  copied by value, with no captured environment. See [callback storage](callback-storage.md).
- Nominal structs/classes, methods, recursive aliases, nominal named-type
  conversions, strings, non-callable nullable/pointer/owned fields and captured callbacks
  remain separate work. Aliases do not approximate those semantics.
- Records cannot cross C ABI or foreign-C++ signatures, including records
  nested in otherwise supported arrays. No external ABI layout compatibility
  is inferred from the internal C++ struct representation.
- Native value storage is not a complete strict-embedded profile. Build-time
  stack/copy budgets, target layout assertions and WCET proofs remain required.
  Instrumentation success does not establish competitive speed or latency.

The ordinary generated record storage contains no managed allocation. Hosted
entry printing and separately linked libraries may still use their own runtime
resources. No whole-process allocation-free claim is made.

## Evidence

The source suite exercises 2,184 inputs plus entry, with an independent Go
oracle, four runtime failure paths, eight currently rejected sources and relocation
identity checks. A separate 640-input native-effect suite compares result,
state trace and call count. KIR tests cover canonical types, invalid operations,
hidden foreign/managed layout rejection, zero/equality and nonmutating
executable emission. See [the run record](verification-results.md#k3n-named-value-record-props)
for actual sanitizer, full-regression and CLI execution results. Two earlier
mixed-path rejections have become positive coverage in the value-path matrix;
the K3n run retains its original eleven-case historical count.
