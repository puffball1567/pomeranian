# Mixed value field and index paths

The direct frontend bridge connects identifier-rooted record/array paths to
both KIR outputs. Examples include `rows[i].value`, `props.rows[i].values[j]`
and arrays of nested records. The same connection handles ordinary assignment,
all eleven fixed-width integer compound operators, increment/decrement,
whole-record/array replacement and for initializer/post clauses.

`examples/components/array-props.km` is a complete development-bridge example.
Its `Card` arrow updates a copy of its named props and returns the new value;
the caller checks that its original props remain unchanged. Both generated
executables print `42`:

```sh
go run ./tools/kinmokusei-bridge -frontend-root <path-to-frontend> \
  -backend go -entry App -executable examples/components/array-props.km > program.go
go run program.go
go run ./tools/kinmokusei-bridge -frontend-root <path-to-frontend> \
  -backend cpp -entry App -executable examples/components/array-props.km > program.cpp
c++ -std=c++20 -O2 program.cpp -o program
./program
```

This is value-data composition, not reactive state, captured callbacks or a
UI renderer. The frontend's normal build/run command remains unconnected.

## KIR contract

`value-set` and `value-update` carry the root binding `Name`, root `Type`, RHS
`Value` and a nonempty `Path`. Each `ValueStep` selects exactly one `Field` or
`Index`; the path is stored outermost first. The selected field/element type is
derived by walking the root type, never trusted from an independent leaf label.
`value-update` additionally carries the checked integer `Operator`. Legacy
array-only and field-only statement encodings remain valid and unchanged.

The validator rejects missing/ambiguous steps, unknown fields, noninteger or
constant-out-of-range indices, mismatched values, invalid updates, and unrelated
legacy address fields on the new operations. Fields and arrays admit only the
existing recursive value types; a path does not bypass the managed-leaf gate.

Go emission uses native assignment/update expressions. C++ stages every index
once, outermost first, then the RHS, before accessing the checked destination.
The final field/element is a reference into the original container, so stores
do not rebuild or copy the entire aggregate. Compound arithmetic uses existing
Go-compatible width/overflow/division/shift helpers, not unchecked C++ signed
compound operators. Bounds checks remain active at every array step.

Mixed reads retain the original root or extend a returned temporary only for
the duration of the expression. Index evaluation precedes the eventual bounds
checks; intermediate arrays/records remain references. The read returns a value,
never a reference that can escape the temporary. Returned-base calls retain
their evaluation before subsequent index calls.

Path indices participate in ownership inference/consumption order, memory-policy
validation, loop/owner restrictions, transitive foreign-effect discovery and
module type discovery. Executable symbol remapping clones/remaps calls inside
path indices without mutating input KIR. Frontend unused-local analysis also
counts these operands. The tests explicitly exercise hidden owner/effect calls
in a later selector; merely supporting the emitter is insufficient.

## Limits and verification

Writes require an identifier root with checked addressability at every step.
Pointers, slices, maps, class/reference fields and writes through returned
temporaries remain outside this profile. There is no new allocation manager,
manual release API, foreign-record ABI or target stack/WCET guarantee. Existing
value-copy semantics and ownership restrictions remain in force.

- Source differential: **91 × (8 widths × 13 updates + 12 compositions) =
  10,556 inputs plus entry**, against separately handwritten Go.
- Source boundaries: eight runtime panic/trap paths, seven rejected sources
  and relocation identity; a production CLI test runs the public example.
- Stateful native composition: **80 × 15 = 1,200 inputs plus entry**, comparing
  result, trace and call count with handwritten Go through separately linked
  native scalar functions. This does not connect source foreign imports.
- Pre-trap ordering: 32 cases compare native Go and C++ O0/O2 traces, covering
  each of two failing dimensions, reads/stores/all thirteen updates, and reads
  from returned temporaries. A matching trap alone is not the assertion.
- KIR validation, memory/loop/ownership/effect traversal, roundtrip and
  nonmutating executable emission have separate gates.
- A KIR-only hosted test repeats 1,024 calls whose selector creates and releases
  an independent temporary owner. This tests automatic cleanup alongside the
  address path, not source-owner support or managed fields inside props.

Actual compiler/tool results and regression scope are recorded in
[verification results](verification-results.md#k3o-mixed-record-and-array-value-paths).
These counts describe workloads, not language completion or runtime performance.
