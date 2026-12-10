# Record composition and interface extension

Copyable structural record types can be combined with `&`. An interface can
reuse the members of one or more named structural bases with `extends`:

```ts
interface Runner { run(value: int64): int64; }
interface Settings { base: int64; }
interface Job extends Runner, Settings { label: string; }

type JobView = (Runner & Settings) & { label: string };

function invoke(job: JobView, value: int64): int64 {
  return job.run(value) + job.base + len(job.label);
}
```

`Job` and `JobView` have the same complete structural shape. The
[runnable example](../examples/record-composition.kirsrc) returns 42.

## Member contracts

Every operand/base must resolve to a concrete copyable structural record.
Interfaces, record aliases, empty records and namespace-qualified published
concrete aliases can supply those records. Forward declarations and diamond
dependencies use ordinary alias resolution; unknown names and cycles reject.

Identical canonical members collapse to one field. A derived interface may
restate an inherited field or method with the same contract. Method parameter
labels do not affect identity; parameter and result types do. A field/method
conflict is an error, including incompatible callback signatures. There is no
implicit overload set, covariant override or selection of the last declaration.
Duplicate members within one interface body still reject.

Intersections are available in aliases and ordinary type annotations, including
function parameters/results. Parentheses group types. For example,
`[2](Runner & Settings)` stores two complete composed values. Function types
retain a complete result type: `() => Runner & Settings` returns a composed
record. A callable itself is not a record intersection operand.

The resulting value still requires an exact field set. A larger interface
does not silently become a smaller base value when assigned or passed to a
function. Construct a value with the requested fields explicitly. Type
composition is separate from subtyping, projection, class inheritance and
native C++ virtual/base-class ABI.

## Storage and ownership

Composition produces one canonical record before KIR emission. Base names and
composition operators create no runtime wrapper, vtable, RTTI descriptor,
allocation or reference count. Ordinary owning strings, fixed arrays and
supported dynamic-array/map fields retain their existing value-copy costs and
automatic cleanup. Method fields use the existing capture-free function-pointer
representation and nullable-call rules.

Copies can replace methods or update owned fields without changing the source
value. Function arguments/results, fixed-array and nested storage, generic
value copies and existing native C++ record/callback adapters compose through
their ordinary contracts. C exports keep their scalar boundary.

Class types, owners, references, tasks/channels/shared handles and capability
fields are not made copyable by `&` or `extends`. Type-dependent generic
compositions are also unsupported. These cases reject instead of erasing a
nominal policy or weakening an ownership/lifetime contract.

## Limits and verification

An intersection chain admits at most 32 operands, and an interface admits at
most 16 directly named bases. The merged shape admits at most 64 distinct fields,
subject to existing storage-unit, nesting, encoding, declaration and module
limits. These are compiler input guards, not runtime heap or execution budgets.

`TestCPPFrontendRecordComposition` compares 96 inputs across twelve scalar/string
families with handwritten Go. Observations include actual callback dispatch,
method replacement, independent scalar/fixed/dynamic-array copies, nested values,
generic copies and all owning bytes/floating bits. A separately compiled C++
client exchanges public composed records and callbacks, calls C++/C scalar
exports and checks copy isolation. A nonallocating scalar-record example also
passes the existing freestanding source profile with an explicit two-scalar-field
record budget and a host-native harness.
No bare-metal execution claim follows from that host check.

Compiler success/rejection paths include forward/diamond resolution, matching
and conflicting signatures, grouped types, capacity boundaries, cycles,
capabilities and exact-shape checks. Koichiro precedes native compilation;
ASan/UBSan and full Valgrind check native programs and the compiler. LSan needs
a working independent leak control. Executed results are recorded in
[compiler verification](koichiro-compiler-verification.md).
